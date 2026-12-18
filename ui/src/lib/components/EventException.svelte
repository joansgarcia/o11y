<script lang='ts'>
  import type { ExceptionItem, Frame } from '../api'
  import { t, tp } from '../i18n/locale.svelte'
  import { Checkbox } from './ui/index.ts'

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

  function formatFrame(frame: Frame): string {
    const position = frame.filename && [frame.filename, frame.lineno, frame.lineno && frame.colno].filter(Boolean).join(':')
    return [frame.function, position].filter(Boolean).join(' @ ')
  }
</script>

{#snippet list(frames: Frame[])}
  <ul>
    {#each frames as frame (frame)}
      <li><code>{formatFrame(frame)}</code></li>
    {/each}
  </ul>
{/snippet}

<h3>{isCause
  ? `${t('event.caused_by')} ${title}`
  : title}</h3>
{#if exception.raw_stack}
  <Checkbox bind:checked={showRaw} label={t('event.raw_stack')} />
{/if}
{#if showRaw}
  <pre>{exception.raw_stack}</pre>
{:else}
  {#each runs as run (run)}
    {#if run.inApp}
      {@render list(run.frames)}
    {:else}
      <details>
        <summary>{tp('event.vendor_frames', run.frames.length)}</summary>
        {@render list(run.frames)}
      </details>
    {/if}
  {/each}
{/if}
