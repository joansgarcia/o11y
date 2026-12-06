import { render } from '@solidjs/web'
import { App } from './App'
import { detectLocale } from './i18n'
import './assets/css/styles.css'

const root = document.getElementById('app')
if (!root)
  throw new Error('missing #app element')

detectLocale()
render(() => <App />, root)
