import type { APIError, IssueItem, IssueSort, ProjectItem } from '../api'
import type { Tab } from '../stores/issues'
import { useNavigate } from '@solidjs/router'
import { createEffect, createSignal, For, onSettled, Show } from 'solid-js'
import { isRegressed, request } from '../api'
import { Layout } from '../components/Layout'
import { Time } from '../components/Time'
import { errorMessage, t, tp } from '../i18n'
import { formatNumber } from '../lib/format'
import { subscribe } from '../realtime'
import { useFail } from '../session'
import { createIssuesStore } from '../stores/issues'

const tabs: Tab[] = ['open', 'resolved', 'ignored', 'all']
const sorts: IssueSort[] = [
  'last_seen',
  'first_seen',
  'events',
  'users',
]
const newForMs = 3600 * 1000

interface IssueRowProps {
  issue: IssueItem
  project: string
  flashes: number
}

interface ProjectList {
  projects: ProjectItem[]
}

export function Issues() {
  const [projects, setProjects] = createSignal<ProjectItem[]>([])
  const [error, setError] = createSignal<APIError>()
  const fail = useFail(setError)
  const store = createIssuesStore(fail, () => setError(undefined))
  const navigate = useNavigate()
  // live is undefined until the stream connects or fails.
  const [live, setLive] = createSignal<boolean>()

  const loadProjects = () => {
    request<ProjectList>('GET', '/api/projects')
      .then(answer => setProjects(answer.projects))
      .catch(fail)
  }

  onSettled(() => {
    loadProjects()
    store.load()
    return subscribe({
      receive: (kind, issue) => {
        if (!projects().some(p => p.id === issue.project_id))
          loadProjects()
        store.receive(kind, issue)
      },
      reload: () => {
        loadProjects()
        store.load()
      },
      setLive,
      leave: () => navigate('/login', { replace: true }),
    })
  })

  const projectName = (id: string) => projects().find(p => p.id === id)?.name ?? ''

  return (
    <Layout>
      <h1>{t('issues.title')}</h1>
      <p role="status" class="connection">
        <Show when={live() !== undefined}>
          {t(live()
            ? 'issues.live'
            : 'issues.reconnecting')}
        </Show>
      </p>
      <Show when={error()}>
        {err => <p role="alert">{errorMessage(err().code)}</p>}
      </Show>
      <div class="filters">
        <label>
          {t('issues.project')}
          <select value={store.view().project} onChange={event => store.show({ project: event.currentTarget.value })}>
            <option value="">{t('issues.all_projects')}</option>
            <For each={projects()}>
              {p => <option value={p.id}>{p.name}</option>}
            </For>
          </select>
        </label>
        <label>
          {t('issues.sort.label')}
          <select value={store.view().sort} onChange={event => store.show({ sort: event.currentTarget.value as IssueSort })}>
            <For each={sorts}>
              {s => <option value={s}>{t(`issues.sort.${s}`)}</option>}
            </For>
          </select>
        </label>
      </div>
      <Show when={store.counts()}>
        {counts => (
          <>
            <div role="tablist" class="tabs">
              <For each={tabs}>
                {status => (
                  <button type="button" role="tab" aria-selected={String(store.view().tab === status) as 'true' | 'false'} onClick={() => store.show({ tab: status })}>
                    {t(`issues.status.${status}`)}
                    {' '}
                    <span class="count">{formatNumber(counts()[status])}</span>
                  </button>
                )}
              </For>
            </div>
            <p>{tp('issues.count', store.issues().length)}</p>
            <Show when={store.issues().length > 0} fallback={<p class="empty">{t('issues.empty')}</p>}>
              <table class="issues">
                <thead>
                  <tr>
                    <th scope="col">{t('issues.column.level')}</th>
                    <th scope="col">{t('issues.column.issue')}</th>
                    <th scope="col">{t('issues.column.project')}</th>
                    <th scope="col">{t('issues.column.events')}</th>
                    <th scope="col">{t('issues.column.users')}</th>
                    <th scope="col">{t('issues.column.last_seen')}</th>
                    <th scope="col">{t('issues.column.first_seen')}</th>
                  </tr>
                </thead>
                <tbody>
                  <For each={store.issues()}>
                    {issue => <IssueRow issue={issue} project={projectName(issue.project_id)} flashes={store.countFlashes(issue.id)} />}
                  </For>
                </tbody>
              </table>
            </Show>
          </>
        )}
      </Show>
    </Layout>
  )
}

function IssueRow(props: IssueRowProps) {
  let row!: HTMLTableRowElement
  const isNew = (): boolean => Date.now() - new Date(props.issue.first_seen).getTime() < newForMs

  createEffect(() => props.flashes, (flashes) => {
    if (!flashes)
      return
    row.classList.remove('flash')
    // Reading the layout restarts the animation of a row already flashed.
    void row.offsetWidth
    row.classList.add('flash')
  })

  return (
    <tr ref={row} onAnimationEnd={() => row.classList.remove('flash')}>
      <td class={`level ${props.issue.level}`}>{props.issue.level}</td>
      <td>
        <a class="title" href={`/issues/${props.issue.id}`}>{props.issue.title}</a>
        <Show when={isRegressed(props.issue)}>
          {' '}
          <span class="mark regression">{t('issues.regression')}</span>
        </Show>
        <Show when={isNew()}>
          {' '}
          <span class="mark new">{t('issues.new')}</span>
        </Show>
        <Show when={props.issue.culprit}>
          <div class="culprit">{props.issue.culprit}</div>
        </Show>
      </td>
      <td>{props.project}</td>
      <td>{formatNumber(props.issue.event_count)}</td>
      <td>{formatNumber(props.issue.user_count)}</td>
      <td><Time value={props.issue.last_seen} /></td>
      <td><Time value={props.issue.first_seen} /></td>
    </tr>
  )
}
