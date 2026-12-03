import { vi } from 'vitest'

export interface Reply {
  status: number
  body?: unknown
}

// A route answers a request, given its JSON body, as "METHOD /path" of the
// API would.
export type Routes = Record<string, (body: unknown) => Reply>

// fakeAPI replaces fetch, the boundary of the UI with the server, with
// routes. A request to any other route fails the test.
export function fakeAPI(routes: Routes): void {
  vi.stubGlobal('fetch', async (input: string, init?: RequestInit) => {
    const route = `${init?.method ?? 'GET'} ${input}`
    const handle = routes[route]
    if (!handle)
      throw new Error(`unexpected request ${route}`)
    const reply = handle(init?.body
      ? JSON.parse(String(init.body))
      : undefined)
    return new Response(reply.body === undefined
      ? null
      : JSON.stringify(reply.body), {
      status: reply.status,
      headers: { 'Content-Type': 'application/json' },
    })
  })
}

export function apiError(status: number, code: string, details: { field: string, code: string }[] = []): Reply {
  return {
    status,
    body: {
      error: { code, message: 'message in English', details },
    },
  }
}

export function ok(body: unknown): Reply {
  return { status: 200, body }
}

// signedIn adds the routes every page behind the Layout calls.
export function signedIn(routes: Routes): Routes {
  return {
    'GET /api/version': () => ok({ version: '1.0.0' }),
    ...routes,
  }
}
