import type { AdminItem, APIError } from '../api'
import { useNavigate } from '@solidjs/router'
import { createSignal, For, onSettled, Show } from 'solid-js'
import { request } from '../api'
import { AdminRow } from '../components/AdminRow'
import { Field } from '../components/Field'
import { Layout } from '../components/Layout'
import { errorMessage, fieldErrorMessage, t } from '../i18n'
import { useFail } from '../session'

export function Admins() {
  const navigate = useNavigate()
  const [admins, setAdmins] = createSignal<AdminItem[]>()
  const [self, setSelf] = createSignal<string>()
  const [error, setError] = createSignal<APIError>()
  // errorSource is the id of the Admin whose row sent the request that
  // failed, or undefined for the form that creates one.
  const [errorSource, setErrorSource] = createSignal<string>()
  const [busy, setBusy] = createSignal(false)
  const fail = useFail(setError)

  const fieldError = (target: string | undefined) => (field: string) => {
    if (errorSource() !== target)
      return undefined
    const found = error()?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  onSettled(() => {
    Promise.all([
      request<{ admin: { id: string } }>('GET', '/api/session'),
      request<{ admins: AdminItem[] }>('GET', '/api/admins'),
    ])
      .then(([session, list]) => {
        setSelf(session.admin.id)
        setAdmins(list.admins)
      })
      .catch(fail)
  })

  const run = async (target: string | undefined, action: () => Promise<void>): Promise<boolean> => {
    setBusy(true)
    setError(undefined)
    setErrorSource(target)
    try {
      await action()
      return true
    }
    catch (err) {
      fail(err)
      return false
    }
    finally {
      setBusy(false)
    }
  }

  const replace = (admin: AdminItem) => setAdmins(list => list?.map(other => other.id === admin.id
    ? admin
    : other))

  const create = (event: SubmitEvent & { currentTarget: HTMLFormElement }) => {
    event.preventDefault()
    const form = event.currentTarget
    const data = new FormData(form)
    return run(undefined, async () => {
      const created = await request<{ admin: AdminItem }>('POST', '/api/admins', {
        email: String(data.get('email') ?? ''),
        name: String(data.get('name') ?? ''),
        password: String(data.get('password') ?? ''),
      })
      setAdmins(list => [
        ...(list ?? []),
        created.admin,
      ])
      form.reset()
    })
  }

  const update = (admin: AdminItem, email: string, name: string) => run(admin.id, async () => {
    const updated = await request<{ admin: AdminItem }>('PUT', `/api/admins/${admin.id}`, { email, name })
    replace(updated.admin)
  })

  const resetPassword = (admin: AdminItem, password: string) => run(admin.id, async () => {
    await request('POST', `/api/admins/${admin.id}/password`, { password })
    replace({ ...admin, temporary_password: true })
  })

  const remove = async (admin: AdminItem) => {
    const deleted = await run(admin.id, async () => {
      await request('DELETE', `/api/admins/${admin.id}`)
      setAdmins(list => list?.filter(other => other.id !== admin.id))
    })
    if (deleted && admin.id === self())
      navigate('/login', { replace: true })
  }

  const formError = fieldError(undefined)

  return (
    <Layout>
      <h1>{t('admins.title')}</h1>
      <p>{t('admins.intro')}</p>
      <Show when={errorSource() !== undefined && error()}>
        {err => <p role="alert">{errorMessage(err().code)}</p>}
      </Show>
      <Show when={admins()}>
        {list => (
          <table class="admins">
            <thead>
              <tr>
                <th scope="col">{t('auth.email')}</th>
                <th scope="col">{t('admins.name')}</th>
                <th scope="col">{t('admins.created')}</th>
                <th scope="col">{t('admins.status')}</th>
                <th scope="col" />
              </tr>
            </thead>
            <tbody>
              <For each={list()}>
                {admin => (
                  <AdminRow
                    admin={admin}
                    self={admin.id === self()}
                    busy={busy()}
                    fieldError={fieldError(admin.id)}
                    onUpdate={(email, name) => update(admin, email, name)}
                    onResetPassword={password => resetPassword(admin, password)}
                    onDelete={() => remove(admin)}
                  />
                )}
              </For>
            </tbody>
          </table>
        )}
      </Show>
      <h2>{t('admins.new')}</h2>
      <form onSubmit={create} novalidate>
        <Field name="email" label={t('auth.email')} type="email" autocomplete="off" error={formError('email')} />
        <Field name="name" label={t('admins.name_optional')} type="text" autocomplete="off" optional error={formError('name')} />
        <Field name="password" label={t('admins.temporary_password')} type="password" autocomplete="new-password" error={formError('password')} />
        <Show when={errorSource() === undefined && error()}>
          {err => <p role="alert">{errorMessage(err().code)}</p>}
        </Show>
        <button type="submit" disabled={busy()}>{t('admins.create')}</button>
      </form>
    </Layout>
  )
}
