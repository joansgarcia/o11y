<script lang='ts'>
  import type { Snippet } from 'svelte'
  import Logo from '#lib/components/Logo.svelte'

  const { children }: { children: Snippet } = $props()
</script>

<main class='auth grid min-h-dvh place-items-center px-5 py-10'>
  <div class='flex w-full max-w-sm flex-col gap-5'>
    <Logo size='hero' />
    {@render children()}
  </div>
</main>
