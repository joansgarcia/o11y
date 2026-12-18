<script lang='ts'>
  import type { ComponentProps } from 'svelte'
  import { t } from '#lib/i18n/locale.svelte.ts'
  import Input from './Input.svelte'

  const eyeIcon = '/assets/icons/eye.svg'
  const eyeOffIcon = '/assets/icons/eye-off.svg'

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
      <span aria-hidden='true' class='icon size-5' style:--icon={`url(${visible ? eyeOffIcon : eyeIcon})`}></span>
    </button>
  {/snippet}
</Input>
