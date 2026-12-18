<script lang='ts'>
  import type { APIError, KeyItem, ProjectItem } from '#lib/api.ts'
  import { resolve } from '$app/paths'
  import { onMount } from 'svelte'
  import { request } from '#lib/api.ts'
  import Band from '#lib/components/Band.svelte'
  import KeyCreateDialog from '#lib/components/KeyCreateDialog.svelte'
  import KeyRevealDialog from '#lib/components/KeyRevealDialog.svelte'
  import KeyRow from '#lib/components/KeyRow.svelte'
  import ProjectSettings from '#lib/components/ProjectSettings.svelte'
  import { Alert, Breadcrumb, Button, EmptyState, Table, Tabs } from '#lib/components/ui/index.ts'
  import { takeKey } from '#lib/handover.ts'
  import { errorMessage, t } from '#lib/i18n/locale.svelte.ts'
  import { failWith } from '#lib/session.ts'

  const { path }: { path: string } = $props()

  const handedOver = takeKey()

  let project = $state.raw<ProjectItem>()
  let keys = $state.raw<KeyItem[]>()
  let revealed = $state.raw(handedOver)
  let revealing = $state(handedOver !== undefined)
  let creating = $state(false)
  let busy = $state(false)
  let error = $state.raw<APIError>()

  const fail = failWith(err => error = err)

  function created(key: KeyItem) {
    keys = [
      ...(keys ?? []),
      key,
    ]
    revealed = key
    revealing = true
  }

  async function revoke(key: KeyItem) {
    busy = true
    error = undefined
    try {
      await request('DELETE', `${path}/keys/${key.id}`)
      keys = keys?.filter(other => other.id !== key.id)
    }
    catch (err) {
      fail(err)
    }
    finally {
      busy = false
    }
  }

  onMount(() => {
    Promise.all([
      request<{ project: ProjectItem }>('GET', path),
      request<{ keys: KeyItem[] }>('GET', `${path}/keys`),
    ])
      .then(([found, list]) => {
        project = found.project
        keys = list.keys
      })
      .catch(fail)
  })
</script>

{#if error}
  <Band><Alert class='w-full'>{errorMessage(error.code)}</Alert></Band>
{/if}
{#if project && keys}
  <Tabs.Root value='keys'>
    <Band inner='flex-col items-stretch justify-start gap-3 pt-4 pb-0'>
      <Breadcrumb
        label={t('project.breadcrumb')}
        items={[
          { label: t('projects.title'), href: resolve('/(app)/projects') },
          { label: project.name },
        ]}
      />
      <div class='flex flex-col gap-1'>
        <div class='flex flex-wrap items-baseline gap-3'>
          <h1>{project.name}</h1>
          <code class='text-sm text-ink-muted'>{project.slug}</code>
        </div>
        <p class='text-ink-muted'>{t('project.intro')}</p>
      </div>
      <Tabs.List>
        <Tabs.Trigger value='keys' count={String(keys.length)}>{t('keys.title')}</Tabs.Trigger>
        <Tabs.Trigger value='settings'>{t('project.settings')}</Tabs.Trigger>
      </Tabs.List>
    </Band>
    <Tabs.Content value='keys' class='mx-auto flex max-w-page flex-col gap-4 px-6 py-5'>
      <div class='flex flex-wrap items-center justify-between gap-3'>
        <p class='max-w-prose text-ink-muted'>{t('keys.description')}</p>
        <Button variant='primary' onclick={() => creating = true}>{t('keys.create')}</Button>
      </div>
      {#if keys.length > 0}
        <Table class='keys'>
          <thead>
            <tr>
              <th scope='col'>{t('keys.label')}</th>
              <th scope='col'>{t('keys.key')}</th>
              <th scope='col'>{t('keys.created')}</th>
              <th scope='col'>{t('keys.last_used')}</th>
              <th scope='col'></th>
            </tr>
          </thead>
          <tbody>
            {#each keys as key (key.id)}
              <KeyRow {key} last={keys.length === 1} {busy} onrevoke={() => revoke(key)} />
            {/each}
          </tbody>
        </Table>
      {:else}
        <EmptyState title={t('keys.empty')} />
      {/if}
    </Tabs.Content>
    <Tabs.Content value='settings' class='mx-auto max-w-page px-6 py-5'>
      <ProjectSettings {project} {path} onsaved={updated => project = updated} />
    </Tabs.Content>
  </Tabs.Root>
  <KeyCreateDialog bind:open={creating} {path} oncreated={created} />
  <KeyRevealDialog bind:open={revealing} key={revealed} />
{/if}
