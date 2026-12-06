import type { EventItem, IssueItem, IssueStatus, ProjectItem } from '../api'
import { useNavigate, useParams } from '@solidjs/router'
import { createMemo, createSignal, Errored, For, Loading, refresh, Show } from 'solid-js'
import { APIError, isRegressed, request } from '../api'
import { EventBreadcrumbs } from '../components/EventBreadcrumbs'
import { EventContext } from '../components/EventContext'
import { EventExceptions } from '../components/EventExceptions'
import { EventGrouping } from '../components/EventGrouping'
import { Layout } from '../components/Layout'
import { Time } from '../components/Time'
import { errorMessage, t } from '../i18n'
import { formatNumber } from '../lib/format'
import { useFail } from '../session'

const actions: Record<IssueStatus, 'issue.reopen' | 'issue.resolve' | 'issue.ignore'> = {
  open: 'issue.reopen',
  resolved: 'issue.resolve',
  ignored: 'issue.ignore',
}
const statuses = Object.keys(actions) as IssueStatus[]

export function Issue() {
  const params = useParams<{ id: string }>()
  const path = () => `/api/issues/${params.id}`

  return (
    <Layout>
      <p><a href="/issues">{t('issue.back')}</a></p>
      <Errored fallback={error => <LoadError error={error()} />}>
        <Loading fallback={<p>{t('app.loading')}</p>}>
          <IssueDetail path={path()} />
        </Loading>
      </Errored>
    </Layout>
  )
}

function IssueDetail(props: { path: string }) {
  const load = useLoad()
  // A change of status writes its answer over the loaded Issue.
  const [issue, setIssue] = createSignal<IssueItem>(() => load<IssueItem>(props.path, 'issue'))
  const [error, setError] = createSignal<APIError>()
  const [busy, setBusy] = createSignal(false)
  const fail = useFail(setError)

  const projects = createMemo(() => load<ProjectItem[]>('/api/projects', 'projects'))

  const setStatus = async (status: IssueStatus) => {
    setBusy(true)
    setError(undefined)
    try {
      const updated = await request<{ issue: IssueItem }>('PUT', `${props.path}/status`, { status })
      setIssue(updated.issue)
    }
    catch (err) {
      fail(err)
    }
    finally {
      setBusy(false)
    }
  }

  const projectName = (id: string) => projects().find(p => p.id === id)?.name ?? ''

  return (
    <>
      <Show when={error()}>
        {err => <p role="alert">{errorMessage(err().code)}</p>}
      </Show>
      <h1>{issue().title}</h1>
      <Show when={isRegressed(issue())}>
        <span class="mark regression">{t('issues.regression')}</span>
      </Show>
      <Show when={issue().culprit}>
        <p class="culprit">{issue().culprit}</p>
      </Show>
      <dl>
        <dt>{t('issue.status')}</dt>
        <dd>{t(`issues.status.${issue().status}`)}</dd>
        <dt>{t('issues.column.level')}</dt>
        <dd class={`level ${issue().level}`}>{issue().level}</dd>
        <dt>{t('issues.column.project')}</dt>
        <dd>{projectName(issue().project_id)}</dd>
        <dt>{t('issues.column.events')}</dt>
        <dd>{formatNumber(issue().event_count)}</dd>
        <dt>{t('issues.column.users')}</dt>
        <dd>{formatNumber(issue().user_count)}</dd>
        <dt>{t('issues.column.first_seen')}</dt>
        <dd><Time value={issue().first_seen} /></dd>
        <dt>{t('issues.column.last_seen')}</dt>
        <dd><Time value={issue().last_seen} /></dd>
      </dl>
      <div class="actions">
        <For each={statuses.filter(status => status !== issue().status)}>
          {status => (
            <button type="button" disabled={busy()} onClick={() => setStatus(status)}>{t(actions[status])}</button>
          )}
        </For>
      </div>
      <IssueEvents path={props.path} />
    </>
  )
}

function IssueEvents(props: { path: string }) {
  const load = useLoad()
  const [selected, setSelected] = createSignal('latest')
  const event = createMemo(() => load<EventItem>(`${props.path}/events/${selected()}`, 'event'))

  const showLatest = () => {
    if (selected() === 'latest')
      refresh(event)
    else
      setSelected('latest')
  }
  const latestButton = (onClick: () => void) => <button type="button" onClick={onClick}>{t('event.latest')}</button>

  return (
    <Errored
      fallback={(error, reset) => (
        <>
          <LoadError error={error()} />
          {latestButton(() => {
            showLatest()
            reset()
          })}
        </>
      )}
    >
      <Loading fallback={<p>{t('app.loading')}</p>}>
        <nav aria-label={t('event.navigation')}>
          <button type="button" disabled={!event().previous_id} onClick={() => setSelected(event().previous_id!)}>{t('event.older')}</button>
          <button type="button" disabled={!event().next_id} onClick={() => setSelected(event().next_id!)}>{t('event.newer')}</button>
          {latestButton(showLatest)}
          {' '}
          <Time value={event().received_at} />
        </nav>
        <EventExceptions exceptions={event().payload.exceptions} />
        <EventBreadcrumbs breadcrumbs={event().payload.breadcrumbs ?? []} since={event().payload.timestamp} />
        <EventContext payload={event().payload} />
        <EventGrouping version={event().grouping_version} components={event().group_components ?? []} />
      </Loading>
    </Errored>
  )
}

function LoadError(props: { error: unknown }) {
  return <p role="alert">{errorMessage((props.error as APIError).code)}</p>
}

function useLoad() {
  const navigate = useNavigate()
  return async <T,>(path: string, field: string): Promise<T> => {
    try {
      const answer = await request<Record<string, T>>('GET', path)
      return answer[field]!
    }
    catch (err) {
      if (err instanceof APIError && err.status === 401)
        navigate('/login', { replace: true })
      throw err
    }
  }
}
