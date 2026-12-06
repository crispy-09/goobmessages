import test from 'node:test'
import assert from 'node:assert/strict'
import { panelList, replyTarget, escapeStep, viewedChat } from './panel.js'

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

test('the panel chat is viewed by id while it exists; Escape goes back, then closes', () => {
  let all = [c('a'), c('b', { unread: true })]
  assert.equal(viewedChat(all, 'b'), 'b')
  all = [c('b', { unread: true }), c('x'), c('a')] // reordered by an incoming message: still b
  assert.equal(viewedChat(all, 'b'), 'b')
  assert.equal(viewedChat(all, ''), '') // the list: nothing viewed
  assert.equal(viewedChat(all.filter((x) => x.id !== 'b'), 'b'), '') // gone: nothing viewed
  assert.equal(escapeStep('b'), 'back')
  assert.equal(escapeStep(''), 'hide')
})
