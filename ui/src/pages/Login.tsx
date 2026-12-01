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
      <h1>{t('auth.sign_in_title')}</h1>
      <Credentials submit={t('auth.sign_in')} passwordAutocomplete="current-password" onSubmit={signIn} />
      <a href="/password">{t('password.link')}</a>
    </main>
  )
}
