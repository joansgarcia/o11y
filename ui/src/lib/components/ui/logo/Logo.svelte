<script lang='ts'>
  import wordmark from '../../../../../../docs/brand/o11y-wordmark.svg?url'

  interface Props {
    size?: 'bar' | 'hero'
    class?: string
  }

  const { size = 'bar', class: className }: Props = $props()

  const mask = `url(${wordmark}) center / contain no-repeat`
</script>

<span
  role='img'
  aria-label='o11y'
  class={[
    'inline-block aspect-[39/21] bg-ink',
    size === 'bar'
      ? 'h-[21px]'
      : 'h-[42px]',
    className,
  ]}
  style:mask
  style:-webkit-mask={mask}
></span>
