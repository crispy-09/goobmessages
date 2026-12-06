import test from 'node:test'
import assert from 'node:assert/strict'
import { panelList, replyTarget } from './panel.js'

const c = (id, extra = {}) => ({ id, name: 'N' + id, preview: '', unread: false, archived: false, ...extra })

test('panel list: unread first, archived left out, search by name', () => {
  const all = [c('1'), c('2', { unread: true }), c('3', { archived: true }), c('4')]
  assert.deepEqual(panelList(all, '').map((x) => x.id), ['2', '1', '4'])
  assert.deepEqual(panelList(all, 'n4').map((x) => x.id), ['4'])
})

test('the reply target stays the chosen chat when the list reorders', () => {
  let all = [c('a'), c('b'), c('c')]
  const chosen = panelList(all, '')[1].id // the user picked the second row: b
  all = [c('c', { unread: true }), c('a'), c('b')] // a message arrived in c and moved it up
  assert.equal(replyTarget(all, chosen).id, 'b')
  assert.equal(replyTarget(all.filter((x) => x.id !== 'b'), chosen), null)
  assert.equal(replyTarget(all, ''), null)
})
