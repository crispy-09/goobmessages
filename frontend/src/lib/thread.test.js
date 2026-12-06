import test from 'node:test'
import assert from 'node:assert/strict'
import { layout, GAP } from './thread.js'

const T = new Date(2026, 5, 10, 12, 0, 0).getTime()
const msg = (id, dt, extra = {}) => ({ id, timestamp: T + dt, fromMe: false, participantId: 'a', text: id, media: [], reactions: [], ...extra })

test('a run of one sender joins; the last bubble ends it', () => {
  const r = layout([msg('1', 0), msg('2', 1000), msg('3', 2000)])
  assert.deepEqual(r.map((x) => [x.first, x.last]), [[true, false], [false, false], [false, true]])
})

test('a pause longer than the gap starts a new run under a separator', () => {
  const r = layout([msg('1', 0), msg('2', GAP + 1)])
  assert.equal(r[0].separator, T)
  assert.equal(r[1].separator, T + GAP + 1)
  assert.deepEqual(r.map((x) => [x.first, x.last]), [[true, true], [true, true]])
})

test('another sender breaks the run; groups name the first and picture the last', () => {
  const r = layout([msg('1', 0), msg('2', 1000, { participantId: 'b' }), msg('3', 2000, { participantId: 'b' }), msg('4', 3000, { fromMe: true, participantId: 'me' })], { isGroup: true })
  assert.deepEqual(r.map((x) => x.showName), [true, true, false, false])
  assert.deepEqual(r.map((x) => x.showPhoto), [true, false, true, false])
})

test('midnight breaks a run even within the gap', () => {
  const late = new Date(2026, 5, 10, 23, 58, 0).getTime() - T
  const r = layout([msg('1', late), msg('2', late + 4 * 60 * 1000)])
  assert.equal(r[1].separator > 0, true)
})

test('only the newest message of mine carries the status, and a failed one always does', () => {
  const r = layout([msg('1', 0, { fromMe: true, state: 'failed' }), msg('2', 1000, { fromMe: true, state: 'read' }), msg('3', 2000, { fromMe: true, state: 'sent' })])
  assert.deepEqual(r.map((x) => x.showStatus), [true, false, true])
})

test('a reply is matched to its original when that is loaded', () => {
  const r = layout([msg('1', 0), msg('2', 1000, { replyToId: '1' }), msg('3', 2000, { replyToId: 'gone' })])
  assert.equal(r[1].replyTo.id, '1')
  assert.equal(r[2].replyTo, null)
})

test('deleted messages never join a run', () => {
  const r = layout([msg('1', 0), msg('2', 1000, { tombstone: true }), msg('3', 2000)])
  assert.deepEqual(r.map((x) => [x.first, x.last]), [[true, true], [true, true], [true, true]])
})
