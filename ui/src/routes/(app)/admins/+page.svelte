<script lang='ts'>
  import type { AdminItem, APIError } from '#lib/api.ts'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import AdminRow from '#lib/components/AdminRow.svelte'
  import Field from '#lib/components/Field.svelte'
  import { errorMessage, fieldErrorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith, leave } from '#lib/session.ts'

  let admins = $state.raw<AdminItem[]>()
  // self is the id of the signed-in Admin.
  let self = $state<string>()
  let error = $state.raw<APIError>()
  // errorSource is the id of the Admin whose row sent the request that
  // failed, or undefined for the form that creates one.
  let errorSource = $state<string>()
  let busy = $state(false)

  const fail = failWith(err => error = err)

  function fieldError(target: string | undefined, field: string): string | undefined {
    if (errorSource !== target)
      return undefined
    const found = error?.details.find(detail => detail.field === field)
    return found
      ? fieldErrorMessage(found.code)
      : undefined
  }

  async function run(target: string | undefined, action: () => Promise<void>): Promise<boolean> {
    busy = true
    error = undefined
    errorSource = target
    try {
      await action()
      return true
    }
    catch (err) {
      fail(err)
      return false
    }
    finally {
      busy = false
    }
  }

  function replace(admin: AdminItem) {
    admins = admins?.map(other => other.id === admin.id
      ? admin
      : other)
  }

  function create(event: SubmitEvent & { currentTarget: HTMLFormElement }) {
    event.preventDefault()
    const form = event.currentTarget
    const data = new FormData(form)
    return run(undefined, async () => {
      const created = await request<{ admin: AdminItem }>('POST', '/api/admins', {
        email: String(data.get('email') ?? ''),
        name: String(data.get('name') ?? ''),
        password: String(data.get('password') ?? ''),
      })
      admins = [
        ...(admins ?? []),
        created.admin,
      ]
      form.reset()
    })
  }

  function update(admin: AdminItem, email: string, name: string) {
    return run(admin.id, async () => {
      const updated = await request<{ admin: AdminItem }>('PUT', `/api/admins/${admin.id}`, { email, name })
      replace(updated.admin)
    })
  }

  function resetPassword(admin: AdminItem, password: string) {
    return run(admin.id, async () => {
      await request('POST', `/api/admins/${admin.id}/password`, { password })
      replace({ ...admin, temporary_password: true })
    })
  }

  async function remove(admin: AdminItem) {
    const deleted = await run(admin.id, async () => {
      await request('DELETE', `/api/admins/${admin.id}`)
      admins = admins?.filter(other => other.id !== admin.id)
    })
    if (deleted && admin.id === self)
      await leave()
  }

  onMount(() => {
    Promise.all([
      request<{ admin: { id: string } }>('GET', '/api/session'),
      request<{ admins: AdminItem[] }>('GET', '/api/admins'),
    ])
      .then(([session, list]) => {
        self = session.admin.id
        admins = list.admins
      })
      .catch(fail)
  })
</script>

<h1>{t('admins.title')}</h1>
<p>{t('admins.intro')}</p>
{#if error && errorSource !== undefined}
  <p role='alert'>{errorMessage(error.code)}</p>
{/if}
{#if admins}
  <table class='admins'>
    <thead>
      <tr>
        <th scope='col'>{t('auth.email')}</th>
        <th scope='col'>{t('admins.name')}</th>
        <th scope='col'>{t('admins.created')}</th>
        <th scope='col'>{t('admins.status')}</th>
        <th scope='col'></th>
      </tr>
    </thead>
    <tbody>
      {#each admins as admin (admin.id)}
        <AdminRow
          {admin}
          self={admin.id === self}
          {busy}
          fieldError={field => fieldError(admin.id, field)}
          onupdate={(email, name) => update(admin, email, name)}
          onresetpassword={password => resetPassword(admin, password)}
          ondelete={() => remove(admin)}
        />
      {/each}
    </tbody>
  </table>
{/if}
<h2>{t('admins.new')}</h2>
<form onsubmit={create} novalidate>
  <Field name='email' label={t('auth.email')} type='email' autocomplete='off' error={fieldError(undefined, 'email')} />
  <Field name='name' label={t('admins.name_optional')} type='text' autocomplete='off' optional error={fieldError(undefined, 'name')} />
  <Field name='password' label={t('admins.temporary_password')} type='password' autocomplete='new-password' error={fieldError(undefined, 'password')} />
  {#if error && errorSource === undefined}
    <p role='alert'>{errorMessage(error.code)}</p>
  {/if}
  <button type='submit' disabled={busy}>{t('admins.create')}</button>
</form>
