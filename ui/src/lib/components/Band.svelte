<script lang="ts">
  import type { HTMLAttributes } from 'svelte/elements'

  type Tone = 'panel' | 'canvas'

  type Props = HTMLAttributes<HTMLElement> & {
    tone?: Tone
    inner?: string
  }

  const tones: Record<Tone, string> = {
    panel: 'bg-panel',
    canvas: 'bg-canvas',
  }

  const {
    tone = 'panel',
    inner = 'py-5',
    class: className,
    children,
    ...rest
  }: Props = $props()
</script>

<section class={['border-b border-line', tones[tone], className]} {...rest}>
  <div
    class={[
      'mx-auto flex max-w-page flex-wrap items-center justify-between gap-x-6 gap-y-3 px-6',
      inner,
    ]}
  >
    {@render children?.()}
  </div>
</section>
