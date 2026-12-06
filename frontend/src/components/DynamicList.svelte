<!--
  A long list of rows of different heights, drawn a screenful at a time (a chat thread: tens of thousands of
  messages scroll as smoothly as ten). Only the rows in view, and `overscan` px either side, are in the page; the rest
  are space. Heights are guessed with `estimate(item)` until a row has been drawn, then measured.
  It is built for lists that grow at both ends and are read from the bottom:
   - it sticks to the bottom while you are there (a new message, an image finishing loading, a window resize);
   - when rows are added above (older history) the rows you are reading stay where they are;
   - a row above the view changing height (an image loading) doesn't move what you are reading.
  row: snippet(item, index). key(item): a stable id. ontop(): called when the view comes within `topMargin` px of the top
  (load older). scrollToKey(key, block) brings a row into view; scrollToEnd() goes to the newest.
-->
<script>
  import { onMount, tick, untrack } from 'svelte'

  let {
    items = [], key, estimate, row, ontop = undefined, overscan = 700, topMargin = 500,
    atBottom = $bindable(true), ...rest
  } = $props()

  let el = $state()
  let viewH = $state(600)
  let scrollTop = $state(0)
  let rev = $state(0) // bumped when a measured height changes
  const heights = new Map() // key -> measured px
  const known = new Map() // key -> the height the layout currently uses (measured, else estimate)
  let stick = true
  let raf = 0

  const off = $derived.by(() => {
    rev
    const n = items.length
    const o = new Float64Array(n + 1)
    for (let i = 0; i < n; i++) {
      const k = key(items[i])
      const h = heights.get(k) ?? estimate(items[i])
      known.set(k, h)
      o[i + 1] = o[i] + h
    }
    return o
  })
  const total = $derived(off[items.length])

  // The rows to draw: the first whose bottom passes (view top - overscan) to the last whose top is before (view bottom + overscan).
  const range = $derived.by(() => {
    const n = items.length
    if (!n) return { start: 0, end: 0 }
    const top = Math.max(0, scrollTop - overscan)
    const bottom = scrollTop + viewH + overscan
    let lo = 0, hi = n - 1
    while (lo < hi) {
      const mid = (lo + hi) >> 1
      if (off[mid + 1] > top) hi = mid
      else lo = mid + 1
    }
    const start = lo
    let end = start
    while (end < n && off[end] < bottom) end++
    return { start, end }
  })
  const shown = $derived(items.slice(range.start, range.end))

  // ---- measuring the drawn rows
  let ro
  const byEl = new Map()
  function measure(node, k) {
    byEl.set(node, k)
    ro?.observe(node)
    return {
      update(next) { byEl.set(node, next) },
      destroy() { byEl.delete(node); ro?.unobserve(node) },
    }
  }
  function onResize(entries) {
    let changed = false
    let shift = 0
    for (const e of entries) {
      const k = byEl.get(e.target)
      if (k === undefined) continue
      const h = Math.round(e.borderBoxSize?.[0]?.blockSize ?? e.target.getBoundingClientRect().height)
      const old = known.get(k)
      if (h === 0 || h === old) { if (h) heights.set(k, h); continue }
      // A row wholly above the view changed: move the scroll position by the same amount, so nothing visibly moves.
      if (!stick && old !== undefined) {
        const i = indexOf(k)
        if (i >= 0 && off[i + 1] <= scrollTop) shift += h - old
      }
      heights.set(k, h)
      known.set(k, h)
      changed = true
    }
    if (!changed) return
    if (shift && el) el.scrollTop += shift
    rev++
    if (stick) queueEnd()
  }
  function indexOf(k) {
    for (let i = range.start; i < range.end; i++) if (key(items[i]) === k) return i
    return -1
  }

  // ---- scrolling
  function onScroll() {
    if (raf) return
    raf = requestAnimationFrame(() => {
      raf = 0
      if (!el) return
      scrollTop = el.scrollTop
      const gap = el.scrollHeight - el.scrollTop - el.clientHeight
      stick = gap < 24
      atBottom = stick
      if (ontop && el.scrollTop < topMargin) ontop()
    })
  }

  let endQueued = false
  function queueEnd() {
    if (endQueued) return
    endQueued = true
    tick().then(() => requestAnimationFrame(() => {
      endQueued = false
      if (el && stick) el.scrollTop = el.scrollHeight
    }))
  }

  /** Goes to the newest row. */
  export function scrollToEnd() {
    stick = true
    atBottom = true
    queueEnd()
  }

  /** Brings the row with this key into view ('center' | 'start' | 'nearest'). Resolves when it is there. */
  export async function scrollToKey(k, block = 'center') {
    const i = items.findIndex((it) => key(it) === k)
    if (i < 0 || !el) return false
    stick = false
    for (let pass = 0; pass < 3; pass++) {
      const h = (off[i + 1] - off[i]) || 0
      let y = off[i]
      if (block === 'center') y = off[i] - (viewH - h) / 2
      else if (block === 'nearest') {
        if (off[i] >= scrollTop && off[i + 1] <= scrollTop + viewH) return true
        y = off[i] < scrollTop ? off[i] : off[i + 1] - viewH
      }
      el.scrollTop = Math.max(0, y)
      scrollTop = el.scrollTop
      await tick()
      await new Promise((r) => requestAnimationFrame(r))
    }
    return true
  }

  // ---- changes to the items
  let prevFirst, prevLen = 0
  $effect(() => {
    const n = items.length
    const first = n ? key(items[0]) : undefined
    untrack(() => {
      if (!el) { prevFirst = first; prevLen = n; return }
      if (prevFirst !== undefined && first !== prevFirst && n > prevLen) {
        // rows were added above: keep the ones being read where they are
        const i = items.findIndex((it) => key(it) === prevFirst)
        if (i > 0 && !stick) { el.scrollTop += off[i]; scrollTop = el.scrollTop }
      } else if (prevFirst === undefined || first !== prevFirst) {
        // a different list altogether (another chat): start at the newest
        stick = true
        atBottom = true
      }
      prevFirst = first
      prevLen = n
      if (stick) queueEnd()
    })
  })

  onMount(() => {
    ro = new ResizeObserver(onResize)
    for (const node of byEl.keys()) ro.observe(node)
    const vro = new ResizeObserver(() => {
      viewH = el.clientHeight
      if (stick) queueEnd()
    })
    vro.observe(el)
    viewH = el.clientHeight
    queueEnd()
    return () => { ro.disconnect(); vro.disconnect(); cancelAnimationFrame(raf) }
  })
</script>

<div bind:this={el} class="dl-scroll gk-scroll" onscroll={onScroll} {...rest}>
  <div class="dl-inner" style="padding-top:{off[range.start]}px; padding-bottom:{Math.max(0, total - off[range.end])}px">
    {#each shown as it, j (key(it))}
      <div class="dl-row" use:measure={key(it)}>{@render row(it, range.start + j)}</div>
    {/each}
  </div>
</div>

<style>
  .dl-scroll { height: 100%; overflow-y: auto; overflow-anchor: none; position: relative; }
  .dl-inner { min-height: 100%; box-sizing: border-box; display: flex; flex-direction: column; justify-content: flex-end; }
  .dl-row { display: flow-root; flex: none; }
</style>
