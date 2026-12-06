<!-- A grey bar standing in for text that is still loading. -->
<script>
  let { width = '60%', height = 12 } = $props()
</script>
<span class="skeleton" style="width:{width};height:{height}px"></span>
<style>
  .skeleton { display: block; border-radius: var(--radius-full); background: var(--fill); animation: pulse 1.4s ease-in-out infinite; }
  @keyframes pulse { 50% { opacity: 0.55 } }
  @media (prefers-reduced-motion: reduce) { .skeleton { animation: none } }
</style>
