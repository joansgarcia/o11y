import type { RouterHistory } from '@solidjs/router'
import { browserHistory, createRouter } from '@solidjs/router'
import { untrack } from 'solid-js'
import { Admins } from './pages/Admins'
import { Bootstrap } from './pages/Bootstrap'
import { Home } from './pages/Home'
import { Issue } from './pages/Issue'
import { Issues } from './pages/Issues'
import { Login } from './pages/Login'
import { Password } from './pages/Password'
import { Project } from './pages/Project'
import { Projects } from './pages/Projects'

export interface AppProps {
  history?: RouterHistory
}

export function App(props: AppProps) {
  const Router = createRouter({
    routes: [
      { path: '/', component: Home },
      { path: '/issues', component: Issues },
      { path: '/issues/:id', component: Issue },
      { path: '/projects', component: Projects },
      { path: '/projects/:id', component: Project },
      { path: '/admins', component: Admins },
      { path: '/login', component: Login },
      { path: '/bootstrap', component: Bootstrap },
      { path: '/password', component: Password },
    ],
    history: untrack(() => props.history) ?? browserHistory(),
  })

  return <Router>{root => <>{root.children}</>}</Router>
}
