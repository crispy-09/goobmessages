// The thread's layout, worked out from the messages alone (pure: no page, tested in thread.test.js): where the time
// separators go, which bubbles join into a run, who gets a name or a picture, and which message carries the status.

export const GAP = 15 * 60 * 1000 // a longer pause starts a new run, under a time separator

/**
 * rows(messages, { isGroup }) → [{ m, separator: ts|0, first, last, showName, showPhoto, showStatus, replyTo }]
 * Messages are oldest first. A run is the messages of one sender with less than GAP between neighbours. Deleted
 * messages (tombstones) and the day change break a run.
 */
export function layout(messages, { isGroup = false } = {}) {
  const byId = new Map()
  for (const m of messages) byId.set(m.id, m)
  let lastMine = -1
  messages.forEach((m, i) => { if (m.fromMe && !m.tombstone) lastMine = i })
  const out = []
  messages.forEach((m, i) => {
    const prev = messages[i - 1]
    const next = messages[i + 1]
    const gapBefore = !prev || m.timestamp - prev.timestamp > GAP || !sameDay(prev.timestamp, m.timestamp)
    const joinsPrev = !!prev && !gapBefore && !prev.tombstone && !m.tombstone && sameSender(prev, m)
    const joinsNext = !!next && !m.tombstone && !next.tombstone && next.timestamp - m.timestamp <= GAP &&
      sameDay(next.timestamp, m.timestamp) && sameSender(next, m)
    out.push({
      m,
      separator: gapBefore ? m.timestamp : 0,
      first: !joinsPrev,
      last: !joinsNext,
      showName: isGroup && !m.fromMe && !joinsPrev && !m.tombstone,
      showPhoto: isGroup && !m.fromMe && !joinsNext && !m.tombstone,
      showStatus: !m.tombstone && m.fromMe && (i === lastMine || m.state === 'failed'),
      replyTo: m.replyToId ? byId.get(m.replyToId) ?? null : null,
    })
  })
  return out
}

function sameSender(a, b) {
  return a.fromMe === b.fromMe && a.participantId === b.participantId
}

function sameDay(a, b) {
  const x = new Date(a), y = new Date(b)
  return x.getFullYear() === y.getFullYear() && x.getMonth() === y.getMonth() && x.getDate() === y.getDate()
}

/** A guess at a row's height before it has been drawn, so the scroll bar and the position are about right. */
export function estimateHeight(r) {
  const m = r.m
  let h = r.separator ? 38 : 0
  if (m.tombstone) return h + 30
  h += r.first ? 8 : 2
  if (r.showName) h += 18
  if (r.replyTo || m.replyToId) h += 40
  for (const md of m.media ?? []) {
    if (md.mime?.startsWith('image/') || md.mime?.startsWith('video/')) {
      const w = Math.min(300, md.width || 300)
      h += (md.width > 0 && md.height > 0 ? Math.min(420, (w * md.height) / md.width) : 225) + 4
    } else h += 48
  }
  if (m.text) h += 12 + Math.ceil((m.text.length * 7.4) / 380) * 20
  if (m.reactions?.length) h += 14
  if (r.showStatus) h += 18
  return h
}
