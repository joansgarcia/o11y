<script lang='ts'>
  import type { ComponentProps } from 'svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'
  import Input from '../input/Input.svelte'

  type Props = Omit<ComponentProps<typeof Input>, 'type' | 'trailing'>

  let { ref = $bindable(null), value = $bindable(''), ...rest }: Props = $props()

  let visible = $state(false)
</script>

<Input bind:ref bind:value type={visible
  ? 'text'
  : 'password'} {...rest}>
  {#snippet trailing()}
    <button
      type='button'
      aria-label={visible
        ? t('auth.hide_password')
        : t('auth.show_password')}
      aria-pressed={visible}
      onclick={() => visible = !visible}
      class='absolute top-0 right-0 inline-flex h-control w-control cursor-pointer items-center justify-center rounded-control text-ink-muted transition-colors hover:text-ink'
    >
      <svg xmlns='http://www.w3.org/2000/svg' class='size-5' viewBox='0 0 24 24' fill='none' stroke='currentColor' stroke-width='1.75' stroke-linecap='round' stroke-linejoin='round' aria-hidden='true'>
        {#if visible}
          <path d='M3 3l18 18' />
          <path d='M10.6 10.6a2 2 0 0 0 2.8 2.8' />
          <path d='M9.4 5.5A9.8 9.8 0 0 1 12 5c5 0 8.5 4.5 9.5 7a12 12 0 0 1-2.6 3.6M6.4 6.5A12 12 0 0 0 2.5 12c1 2.5 4.5 7 9.5 7a9.5 9.5 0 0 0 4-.9' />
        {:else}
          <path d='M2.5 12C3.5 9.5 7 5 12 5s8.5 4.5 9.5 7c-1 2.5-4.5 7-9.5 7s-8.5-4.5-9.5-7Z' />
          <circle cx='12' cy='12' r='3' />
        {/if}
      </svg>
    </button>
  {/snippet}
</Input>
