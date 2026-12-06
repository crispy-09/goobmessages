import test from 'node:test'
import assert from 'node:assert/strict'
import { quickTimes, toField, fromField, whenText } from './when.js'

test('quick times: tonight and tomorrow morning at fixed hours', () => {
  const now = new Date(2026, 11, 6, 14, 10)
  const q = quickTimes(now)
  assert.deepEqual(q.map((x) => x.label), ['In 1 hour', 'Tonight', 'Tomorrow morning'])
  assert.equal(new Date(q[1].at).getHours(), 20)
  assert.equal(new Date(q[2].at).getDate(), 7)
  assert.equal(new Date(q[2].at).getHours(), 8)
})
test('tonight disappears late in the evening', () => {
  const q = quickTimes(new Date(2026, 11, 6, 19, 45))
  assert.deepEqual(q.map((x) => x.label), ['In 1 hour', 'Tomorrow morning'])
})
test('field round trip', () => {
  const ms = new Date(2026, 11, 6, 20, 5).getTime()
  assert.equal(fromField(toField(ms)), ms)
  assert.ok(Number.isNaN(fromField('')))
})
test('whenText names today and tomorrow', () => {
  const now = new Date(2026, 11, 6, 9, 0).getTime()
  assert.match(whenText(new Date(2026, 11, 6, 20, 0).getTime(), now), /^today/)
  assert.match(whenText(new Date(2026, 11, 7, 8, 0).getTime(), now), /^tomorrow/)
})
