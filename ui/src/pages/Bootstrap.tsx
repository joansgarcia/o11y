import { useLocation, useNavigate } from '@solidjs/router'
import { Show } from 'solid-js'
import { request } from '../api'
import { Credentials } from '../components/Credentials'
import { LocaleSelect } from '../components/LocaleSelect'
import { t } from '../i18n'

// Bootstrap creates the first Admin with the token of the installation URL
// the server logs while no Admin exists.
export function Bootstrap() {
  const navigate = useNavigate()
  const location = useLocation()
  const token = () => new URLSearchParams(location.search).get('token') ?? ''

  const create = async (email: string, password: string) => {
    await request('POST', '/api/bootstrap', {
      token: token(),
      email,
      password,
    })
    navigate('/login', { replace: true })
  }

  return (
    <main class="auth">
      <LocaleSelect />
      <h1>{t('bootstrap.title')}</h1>
      <Show when={token()} fallback={<p>{t('bootstrap.missing_token')}</p>}>
        <p>{t('bootstrap.intro')}</p>
        <Credentials submit={t('bootstrap.submit')} passwordAutocomplete="new-password" onSubmit={create} />
      </Show>
    </main>
  )
}
