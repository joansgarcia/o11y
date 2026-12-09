import { o11y } from '@geto11y/browser'

const ENDPOINT = import.meta.env.VITE_O11Y_ENDPOINT ?? 'http://127.0.0.1:8090'
const INGEST_KEY = import.meta.env.VITE_O11Y_INGEST_KEY

interface Failure {
  id: string
  label: string
  description: string
  run: () => void | Promise<void>
}

const failures: Failure[] = [
  {
    id: 'throw',
    label: 'Throw in a click handler',
    description: 'An uncaught error, with the User, a tag and the automatic Breadcrumb of the click',
    run: () => {
      chargeCard(0)
    },
  },
  {
    id: 'reject',
    label: 'Reject a promise',
    description: 'An unhandled promise rejection',
    run: () => {
      // The missing await is the bug this button shows.
      syncInventory()
    },
  },
  {
    id: 'fetch',
    label: 'Fail after a fetch',
    description: 'A chained error (cause), with the automatic Breadcrumbs of a fetch and a console.warn',
    run: async () => {
      const response = await fetch('/inventory.json', {
        headers: { Accept: 'application/json' },
      })
      console.warn('inventory answered', response.status)
      throw new Error('inventory is unavailable', {
        cause: new Error(`upstream answered ${response.status}`),
      })
    },
  },
  {
    id: 'navigate',
    label: 'Fail after navigating',
    description: 'An error after history.pushState, which leaves a navigation Breadcrumb',
    run: () => {
      history.pushState({}, '', `/orders/${Date.now()}`)
      throw new TypeError('order is not loaded')
    },
  },
  {
    id: 'warn',
    label: 'Report a warning',
    description: 'A handled warning with a Custom Group Key: every provider lands in the same Issue',
    run: () => {
      const provider = Math.random() < 0.5
        ? 'acme'
        : 'zeta'
      const eventId = o11y.captureException(new Error(`payment provider ${provider} timed out`), {
        groupKey: ['payment-timeout'],
        level: 'warning',
        extra: { provider },
      })
      log(`reported a warning as Event ${eventId}`)
    },
  },
]

if (!INGEST_KEY) {
  log('VITE_O11Y_INGEST_KEY is not set: copy .env.example to .env, paste the Ingest Key of a Project and restart Vite.')
}
else {
  o11y.init({
    endpoint: ENDPOINT,
    ingestKey: INGEST_KEY,
    environment: 'development',
    release: 'example-browser@0.0.0',
    debug: true,
  })
  log(`reporting to ${ENDPOINT}`)
  render()
}

// Every button but the warning fails on purpose, so its error reaches the SDK uncaught.
function render(): void {
  const list = document.querySelector<HTMLUListElement>('#failures')!
  const user = document.querySelector<HTMLInputElement>('#user')!

  for (const failure of failures) {
    const button = document.createElement('button')
    button.type = 'button'
    // The id names the button in the Breadcrumb of its click.
    button.id = failure.id
    button.textContent = failure.label
    button.addEventListener('click', () => {
      o11y.setUser(user.value
        ? { id: user.value }
        : null)
      // The page has one scope: the tag stays on every later Event until the next click replaces it.
      o11y.setTag('button', failure.id)
      log(`${failure.label}…`)
      return failure.run()
    })

    const item = document.createElement('li')
    item.append(button, ` ${failure.description}`)
    list.append(item)
  }
}

function log(message: string): void {
  document.querySelector('#log')!.textContent += `${message}\n`
}

function chargeCard(amount: number): string {
  if (amount <= 0)
    throw new RangeError(`cannot charge ${amount}`)
  return `charged ${amount}`
}

async function syncInventory(): Promise<never> {
  throw new Error('inventory sync failed')
}
