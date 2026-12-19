<script lang='ts'>
  import type { ExceptionItem, Frame } from '../api'
  import { t, tp } from '../i18n/locale.svelte'
  import Band from './Band.svelte'
  import { Checkbox, EmptyState } from './ui/index.ts'

  interface Props {
    exception: ExceptionItem
    isCause: boolean
  }

  interface FrameRun {
    inApp: boolean
    frames: Frame[]
  }

  const { exception, isCause }: Props = $props()

  let showRaw = $state(false)

  const title = $derived([exception.type, exception.message].filter(Boolean).join(': '))
  const runs = $derived(splitRuns(exception.frames ?? []))

  function splitRuns(frames: Frame[]): FrameRun[] {
    const split: FrameRun[] = []
    for (const frame of frames) {
      const inApp = frame.in_app === true
      const last = split.at(-1)
      if (last?.inApp === inApp) {
        last.frames.push(frame)
      }
      else {
        split.push({
          inApp,
          frames: [frame],
        })
      }
    }
    return split
  }

  function formatPosition(frame: Frame): string {
    return frame.filename
      ? [frame.filename, frame.lineno, frame.lineno && frame.colno].filter(Boolean).join(':')
      : ''
  }
</script>

{#snippet list(frames: Frame[], inApp: boolean)}
  <ul>
    {#each frames as frame (frame)}
      <li class={[
        'border-t border-line font-mono',
        inApp ? 'bg-panel py-4' : 'bg-canvas py-3 text-ink-muted',
      ]}>
        <div class='mx-auto flex max-w-page flex-wrap items-baseline justify-between gap-x-4 gap-y-1 px-6'>
          <span class={['break-all', inApp && 'font-semibold']}>{frame.function ?? ''}</span>
          <span class='break-all'>{formatPosition(frame)}</span>
        </div>
      </li>
    {/each}
  </ul>
{/snippet}

<Band tone='canvas' inner='py-3'>
  <h3 class='min-w-0 break-words'>{isCause
    ? `${t('event.caused_by')} ${title}`
    : title}</h3>
  {#if exception.raw_stack}
    <Checkbox bind:checked={showRaw} label={t('event.raw_stack')} />
  {/if}
</Band>
{#if showRaw}
  <div class='mx-auto max-w-page px-6 py-4'>
    <pre>{exception.raw_stack}</pre>
  </div>
{:else if !runs.length}
  <div class='px-6 py-6'>
    <EmptyState title={t('event.empty.frames_title')} text={t('event.empty.frames_text')} />
  </div>
{:else}
  {#each runs as run (run)}
    {#if run.inApp}
      {@render list(run.frames, true)}
    {:else}
      <details>
        <summary class='mx-auto max-w-page cursor-pointer border-t border-line bg-canvas px-6 py-3 text-ink-muted'>{tp('event.vendor_frames', run.frames.length)}</summary>
        {@render list(run.frames, false)}
      </details>
    {/if}
  {/each}
{/if}
