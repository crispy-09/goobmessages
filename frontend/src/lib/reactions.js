// The reaction chips under a message. The backend already turns custom reactions (stickers, photomoji: an id and a
// picture, no emoji) into one chip marked custom; this is the page's own guard as well, for messages kept from
// before that and for anything else that isn't an emoji: such text is never shown, it joins the custom chip.

const EMOJI = /^(?:\p{Extended_Pictographic}|\p{Emoji_Component}|\p{Emoji_Modifier}|‍|️|︎|⃣)+$/u

/** Whether a reaction's text is an emoji (or a short run of them) that can be drawn as it is. */
export function isReactionEmoji(s) {
  if (typeof s !== 'string' || !s || s.length > 32 || !EMOJI.test(s)) return false
  if (/[\d#*]/.test(s) && !s.includes('⃣')) return false // digits only as keycaps
  return /\p{Extended_Pictographic}|\p{Regional_Indicator}|⃣/u.test(s)
}

/**
 * chips(reactions) → [{ key, emoji, count, byMe, custom }]: one per emoji, and every custom or unreadable reaction
 * together in one custom chip (no emoji), last.
 */
export function chips(reactions) {
  const out = []
  let custom = null
  for (const r of reactions ?? []) {
    const count = Math.max(1, Number(r?.count) || 1)
    if (!r?.custom && isReactionEmoji(r?.emoji)) {
      out.push({ key: 'e:' + r.emoji, emoji: r.emoji, count, byMe: !!r.byMe, custom: false })
      continue
    }
    if (!custom) custom = { key: 'custom', emoji: '', count: 0, byMe: false, custom: true }
    custom.count += count
    custom.byMe = custom.byMe || !!r?.byMe
  }
  if (custom) out.push(custom)
  return out
}

/** The count as drawn on a chip: none for one, "99+" past 99. */
export const chipCount = (n) => (n > 99 ? '99+' : n > 1 ? String(n) : '')
