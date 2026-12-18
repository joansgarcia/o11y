<script lang='ts'>
  import type { AdminItem, APIError } from '#lib/api.ts'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import AdminRow from '#lib/components/AdminRow.svelte'
  import Band from '#lib/components/Band.svelte'
  import { Alert, Button, Input, notify, PasswordInput, Table } from '#lib/components/ui/index.ts'
  import { errorMessage, fieldErrorMessage, t, tp } from '#lib/i18n/locale.svelte.ts'
  import { failWith, leave } from '#lib/session.ts'

  let admins = $state.raw<AdminItem[]>()
  let self = $state<string>()
  let error = $state.raw<APIError>()
  let errorSource = $state<string>()
  let busy = $state(false)

  const fail = failWith((err) => {
    error = err
    if (errorSource !== undefined)
      notify(errorMessage(err.code))
  })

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

<Band>
  <div class='flex flex-wrap items-baseline gap-3'>
    <h1>{t('admins.title')}</h1>
    {#if admins}
      <span class='font-mono text-sm text-ink-muted'>{tp('admins.count', admins.length)}</span>
    {/if}
  </div>
  <p class='text-ink-muted'>{t('admins.intro')}</p>
</Band>
{#if admins}
  <div class='mx-auto max-w-page px-6 py-5'>
    <Table class='admins'>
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
    </Table>
  </div>
{/if}
<Band tone='canvas' inner='flex-col items-stretch justify-start'>
  <h2>{t('admins.new')}</h2>
  <form class='flex flex-wrap items-start gap-4' onsubmit={create} novalidate>
    <Input name='email' label={t('auth.email')} type='email' autocomplete='off' error={fieldError(undefined, 'email')} required />
    <Input name='name' label={t('admins.name_optional')} type='text' autocomplete='off' error={fieldError(undefined, 'name')} />
    <PasswordInput name='password' label={t('admins.temporary_password')} autocomplete='new-password' error={fieldError(undefined, 'password')} required />
    <Button variant='primary' type='submit' class='sm:mt-7' disabled={busy}>{t('admins.create')}</Button>
  </form>
  {#if error && errorSource === undefined}
    <Alert>{errorMessage(error.code)}</Alert>
  {/if}
</Band>
