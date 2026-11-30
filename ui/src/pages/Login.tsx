import { useNavigate } from '@solidjs/router'
import { request } from '../api'
import { Credentials } from '../components/Credentials'
import { LocaleSelect } from '../components/LocaleSelect'
import { t } from '../i18n'

export function Login() {
  const navigate = useNavigate()

  const signIn = async (email: string, password: string) => {
    await request('POST', '/api/login', { email, password })
    navigate('/', { replace: true })
  }

  return (
    <main class="auth">
      <LocaleSelect />
      <h1>{t('auth.signInTitle')}</h1>
      <Credentials submit={t('auth.signIn')} passwordAutocomplete="current-password" onSubmit={signIn} />
    </main>
  )
}
