// Times for Send Later: the quick choices, and the local date-time text a datetime-local field uses.

/** The quick choices from `now` (a Date): label and unix milliseconds. Tonight is left out once 7:30 pm has passed. */
export function quickTimes(now = new Date()) {
  const out = [{ label: 'In 1 hour', at: now.getTime() + 3600_000 }]
  const tonight = new Date(now); tonight.setHours(20, 0, 0, 0)
  if (tonight.getTime() - now.getTime() > 30 * 60_000) out.push({ label: 'Tonight', at: tonight.getTime() })
  const tomorrow = new Date(now); tomorrow.setDate(tomorrow.getDate() + 1); tomorrow.setHours(8, 0, 0, 0)
  out.push({ label: 'Tomorrow morning', at: tomorrow.getTime() })
  return out
}

const pad = (n) => String(n).padStart(2, '0')
/** Unix ms to the value of a datetime-local field (local time, minutes). */
export function toField(ms) {
  const d = new Date(ms)
  return `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}T${pad(d.getHours())}:${pad(d.getMinutes())}`
}
/** The value of a datetime-local field to unix ms (NaN when empty). */
export function fromField(v) { return v ? new Date(v).getTime() : NaN }

/** "Tue 8:00 PM", "Today 8:00 PM" for a time in the near future. */
export function whenText(ms, now = Date.now()) {
  const d = new Date(ms), n = new Date(now)
  const time = d.toLocaleTimeString([], { hour: 'numeric', minute: '2-digit' })
  if (d.toDateString() === n.toDateString()) return `today ${time}`
  const t = new Date(now + 86400_000)
  if (d.toDateString() === t.toDateString()) return `tomorrow ${time}`
  return `${d.toLocaleDateString([], { weekday: 'short', month: 'short', day: 'numeric' })} ${time}`
}
