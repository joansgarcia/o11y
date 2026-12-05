import type { ExceptionItem, Frame } from '../api'
import { createSignal, For, Show } from 'solid-js'
import { t, tp } from '../i18n'

interface Run {
  inApp: boolean
  frames: Frame[]
}

export function EventExceptions(props: { exceptions: ExceptionItem[] }) {
  return (
    <section>
      <h2>{t('event.exception')}</h2>
      <For each={props.exceptions}>
        {(exception, index) => <ExceptionBlock exception={exception} cause={index() > 0} />}
      </For>
    </section>
  )
}

function ExceptionBlock(props: { exception: ExceptionItem, cause: boolean }) {
  const [raw, setRaw] = createSignal(false)
  const title = () => [props.exception.type, props.exception.message].filter(Boolean).join(': ')

  return (
    <>
      <h3>
        {props.cause
          ? `${t('event.caused_by')} ${title()}`
          : title()}
      </h3>
      <Show when={props.exception.raw_stack}>
        <label>
          <input type="checkbox" checked={raw()} onChange={event => setRaw(event.currentTarget.checked)} />
          {t('event.raw_stack')}
        </label>
      </Show>
      <Show when={raw()} fallback={<Frames frames={props.exception.frames ?? []} />}>
        <pre>{props.exception.raw_stack}</pre>
      </Show>
    </>
  )
}

function Frames(props: { frames: Frame[] }) {
  return (
    <For each={splitRuns(props.frames)}>
      {run => (
        <Show when={!run.inApp} fallback={<FrameList frames={run.frames} />}>
          <details>
            <summary>{tp('event.vendor_frames', run.frames.length)}</summary>
            <FrameList frames={run.frames} />
          </details>
        </Show>
      )}
    </For>
  )
}

function FrameList(props: { frames: Frame[] }) {
  return (
    <ul>
      <For each={props.frames}>
        {frame => <li><code>{formatFrame(frame)}</code></li>}
      </For>
    </ul>
  )
}

// splitRuns groups the consecutive frames of the same kind, so the vendor
// frames fold where they are and the order of the stack stays.
function splitRuns(frames: Frame[]): Run[] {
  const runs: Run[] = []
  for (const frame of frames) {
    const inApp = frame.in_app === true
    const last = runs.at(-1)
    if (last?.inApp === inApp) {
      last.frames.push(frame)
    }
    else {
      runs.push({
        inApp,
        frames: [frame],
      })
    }
  }
  return runs
}

function formatFrame(frame: Frame): string {
  const position = [frame.filename, frame.lineno, frame.lineno && frame.colno].filter(Boolean).join(':')
  return [frame.function, position].filter(Boolean).join(' @ ')
}
