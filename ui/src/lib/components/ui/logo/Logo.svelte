<script lang='ts'>
  interface Props {
    size?: 'bar' | 'hero'
    class?: string
  }

  const { size = 'bar', class: className }: Props = $props()
</script>

<svg
  xmlns='http://www.w3.org/2000/svg'
  viewBox='0 0 39 21'
  fill='none'
  role='img'
  aria-label='o11y'
  class={[
    'inline-block aspect-39/21 text-ink',
    size === 'bar'
      ? 'h-5.25'
      : 'h-10.5',
    className,
  ]}
>
  <path fill='currentColor' d='M8,0A8,8 0 1,0 8,16A8,8 0 1,0 8,0ZM8,2A6,6 0 1,1 8,14A6,6 0 1,1 8,2ZM18.5,6L19.5,6Q20,6 20,6.5L20,15.5Q20,16 19.5,16L18.5,16Q18,16 18,15.5L18,6.5Q18,6 18.5,6ZM22.5,0L23.5,0Q24,0 24,0.5L24,15.5Q24,16 23.5,16L22.5,16Q22,16 22,15.5L22,0.5Q22,0 22.5,0Z' />
  <path fill='none' stroke='currentColor' stroke-width='2' stroke-linecap='round' stroke-linejoin='round' d='M28,5L32.5,14.5M37,5L31.5,18Q30.5,20 28.5,20' />
</svg>
