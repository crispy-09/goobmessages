import test from 'node:test'
import assert from 'node:assert/strict'
import { chips, isReactionEmoji, chipCount } from './reactions.js'

const uuid = 'b96bba76-2f60-47bc-9d0e-000000000000'

test('emoji are drawn, ids and text never are', () => {
  for (const s of ['❤️', '👍🏽', '👨‍👩‍👧', '🇳🇱', '1️⃣', '😂😂']) assert.ok(isReactionEmoji(s), s)
  for (const s of [uuid, ':custom:', 'ok', '12', '', 'a👍', '😂'.repeat(20), null, undefined]) assert.ok(!isReactionEmoji(s), String(s))
})

test('custom reactions and anything unreadable join one custom chip, last', () => {
  const got = chips([
    { emoji: uuid, count: 1, byMe: false }, // a message cached before the backend marked custom ones
    { emoji: '❤️', count: 2, byMe: true },
    { emoji: '', count: 1, byMe: true, custom: true },
    { emoji: 'x'.repeat(500), count: 3 },
  ])
  assert.deepEqual(got, [
    { key: 'e:❤️', emoji: '❤️', count: 2, byMe: true, custom: false },
    { key: 'custom', emoji: '', count: 5, byMe: true, custom: true },
  ])
  assert.ok(!JSON.stringify(got).includes(uuid))
  assert.deepEqual(chips(null), [])
})

test('chip counts stay short', () => {
  assert.equal(chipCount(1), '')
  assert.equal(chipCount(7), '7')
  assert.equal(chipCount(1234), '99+')
})
