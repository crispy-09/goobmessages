<!-- A small spinner in the surrounding text colour. -->
<script>
  let { size = 14 } = $props()
</script>
<span class="spinner" style="width:{size}px;height:{size}px" role="status" aria-label="Loading"></span>
<style>
  .spinner { display: inline-block; flex: none; border-radius: 50%; border: 2px solid currentColor; border-top-color: transparent; animation: spin 0.8s linear infinite; opacity: 0.7; }
  @keyframes spin { to { transform: rotate(360deg) } }
  @media (prefers-reduced-motion: reduce) { .spinner { animation-duration: 3s } }
</style>
