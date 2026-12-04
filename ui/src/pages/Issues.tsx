import type { APIError, IssueItem, IssuePage, IssueSort, IssueStatus, ProjectItem } from '../api'
import { createSignal, For, onSettled, Show } from 'solid-js'
import { request } from '../api'
import { Layout } from '../components/Layout'
import { formatDate, formatISO, formatNumber } from '../format'
import { errorMessage, t, tp } from '../i18n'
import { useFail } from '../session'

type Tab = IssueStatus | 'all'

const tabs: Tab[] = ['open', 'resolved', 'ignored', 'all']
const sorts: IssueSort[] = [
  'last_seen',
  'first_seen',
  'events',
  'users',
]
// newFor is how long an Issue counts as new after its first Event, in ms.
const newFor = 3600 * 1000

export function Issues() {
  const [page, setPage] = createSignal<IssuePage>()
  const [projects, setProjects] = createSignal<ProjectItem[]>([])
  const [tab, setTab] = createSignal<Tab>('open')
  const [project, setProject] = createSignal('')
  const [sort, setSort] = createSignal<IssueSort>('last_seen')
  const [error, setError] = createSignal<APIError>()
  const fail = useFail(setError)
  // latest drops the response of a load that a newer one replaced.
  let latest = 0

  // A plain async load writes the list, never a createMemo(async): the
  // Realtime stream will upsert into it too (ADR 0003).
  const load = (next: { tab: Tab, project: string, sort: IssueSort }) => {
    const id = ++latest
    const query = new URLSearchParams({ status: next.tab, sort: next.sort })
    if (next.project)
      query.set('project', next.project)
    request<IssuePage>('GET', `/api/issues?${query}`)
      .then((loaded) => {
        if (id === latest)
          setPage(loaded)
      })
      .catch(fail)
  }

  const change = (next: Partial<{ tab: Tab, project: string, sort: IssueSort }>) => {
    const query = { tab: next.tab ?? tab(), project: next.project ?? project(), sort: next.sort ?? sort() }
    setTab(query.tab)
    setProject(query.project)
    setSort(query.sort)
    load(query)
  }

  onSettled(() => {
    request<{ projects: ProjectItem[] }>('GET', '/api/projects')
      .then(list => setProjects(list.projects))
      .catch(fail)
    load({ tab: 'open', project: '', sort: 'last_seen' })
  })

  const projectName = (id: string) => projects().find(p => p.id === id)?.name ?? ''

  return (
    <Layout>
      <h1>{t('issues.title')}</h1>
      <Show when={error()}>
        {err => <p role="alert">{errorMessage(err().code)}</p>}
      </Show>
      <div class="filters">
        <label>
          {t('issues.project')}
          <select value={project()} onChange={event => change({ project: event.currentTarget.value })}>
            <option value="">{t('issues.all_projects')}</option>
            <For each={projects()}>
              {p => <option value={p.id}>{p.name}</option>}
            </For>
          </select>
        </label>
        <label>
          {t('issues.sort.label')}
          <select value={sort()} onChange={event => change({ sort: event.currentTarget.value as IssueSort })}>
            <For each={sorts}>
              {s => <option value={s}>{t(`issues.sort.${s}`)}</option>}
            </For>
          </select>
        </label>
      </div>
      <Show when={page()}>
        {p => (
          <>
            <div role="tablist" class="tabs">
              <For each={tabs}>
                {status => (
                  <button type="button" role="tab" aria-selected={String(tab() === status) as 'true' | 'false'} onClick={() => change({ tab: status })}>
                    {t(`issues.status.${status}`)}
                    {' '}
                    <span class="count">{formatNumber(p().counts[status])}</span>
                  </button>
                )}
              </For>
            </div>
            <p>{tp('issues.count', p().issues.length)}</p>
            <Show when={p().issues.length > 0} fallback={<p class="empty">{t('issues.empty')}</p>}>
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
                  <For each={p().issues}>
                    {issue => <IssueRow issue={issue} project={projectName(issue.project_id)} />}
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

function IssueRow(props: { issue: IssueItem, project: string }) {
  const regressed = () => props.issue.status === 'open' && props.issue.regressed_at !== null
  const isNew = () => Date.now() - new Date(props.issue.first_seen).getTime() < newFor

  return (
    <tr>
      <td class={`level ${props.issue.level}`}>{props.issue.level}</td>
      <td>
        <span class="title">{props.issue.title}</span>
        <Show when={regressed()}>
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

function Time(props: { value: string }) {
  return <time datetime={props.value} title={formatISO(props.value)}>{formatDate(props.value)}</time>
}
