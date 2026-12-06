import { useNavigate } from '@solidjs/router'
import { APIError, request } from '../api'
import { Credentials } from '../components/Credentials'
import { LocaleSelect } from '../components/LocaleSelect'
import { t } from '../i18n'
import { handOverSignIn } from '../lib/handover'

export function Login() {
  const navigate = useNavigate()

  const signIn = async (email: string, password: string) => {
    try {
      await request('POST', '/api/login', { email, password })
    }
    catch (err) {
      if (!(err instanceof APIError && err.code === 'password_change_required'))
        throw err
      handOverSignIn({ email, password })
      navigate('/password')
      return
    }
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
