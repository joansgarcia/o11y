import type { RouterHistory } from '@solidjs/router'
import { browserHistory, createRouter } from '@solidjs/router'
import { untrack } from 'solid-js'
import { Bootstrap } from './pages/Bootstrap'
import { Issues } from './pages/Issues'
import { Login } from './pages/Login'
import { Password } from './pages/Password'

export interface AppProps {
  // history is the browser history, or a memory history in tests.
  history?: RouterHistory
}

export function App(props: AppProps) {
  const Router = createRouter({
    routes: [
      { path: '/', component: Issues },
      { path: '/login', component: Login },
      { path: '/bootstrap', component: Bootstrap },
      { path: '/password', component: Password },
    ],
    // The router reads its history once; a later one would be ignored.
    history: untrack(() => props.history) ?? browserHistory(),
  })

  return <Router>{root => <>{root.children}</>}</Router>
}
