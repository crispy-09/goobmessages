// Small helpers the panes share.

export const plural = (n, one, many = one + 's') => `${Number(n).toLocaleString()} ${n === 1 ? one : many}`

/**
 * A short sentence for an error from Go. Wrapped details (after the first colon) and anything with an address in
 * it are left out: the window never shows raw errors with URLs.
 */
export function errorText(e, fallback = 'Something went wrong. Try again.') {
  let m = String(e?.message ?? e ?? '')
  try {
    const j = JSON.parse(m)
    if (j && typeof j.message === 'string') m = j.message
  } catch {}
  m = m.split(':')[0].trim()
  if (!m || /\/\/|https?|\d+\.\d+\.\d+/i.test(m) || m.length > 120) return fallback
  m = m[0].toUpperCase() + m.slice(1)
  return /[.!?]$/.test(m) ? m : m + '.'
}

/** Whether a key press is typing (in a field), so app shortcuts leave it alone. */
export function isTyping(e) {
  const t = e.target
  if (!(t instanceof HTMLElement)) return false
  return t.isContentEditable || ['INPUT', 'TEXTAREA', 'SELECT'].includes(t.tagName)
}

/** Space should press a focused button or switch, not toggle playback. */
export function spaceBelongsToTarget(e) {
  const t = e.target
  if (!(t instanceof HTMLElement)) return false
  if (isTyping(e) || t.tagName === 'BUTTON') return true
  return ['button', 'switch', 'slider', 'menu', 'menuitem', 'menuitemradio', 'radio', 'checkbox', 'tab'].includes(t.getAttribute('role') ?? '')
}
