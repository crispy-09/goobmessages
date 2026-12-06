// A person's colour: one of the suite's palette tokens, picked from their name or id, so it follows the theme.
const hues = ['blue', 'teal', 'green', 'indigo', 'purple', 'pink', 'orange']
export function paletteVar(seed) {
  let h = 0
  for (const ch of String(seed ?? '')) h = (h * 31 + ch.codePointAt(0)) >>> 0
  return `var(--palette-${hues[h % hues.length]})`
}
