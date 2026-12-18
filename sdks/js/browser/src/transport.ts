import type { Transport } from '@geto11y/core'

const INGEST_PATH = '/api/ingest/events'
// Requests that outlive the page share 64 KiB per document; the rest is left
// to the host application.
const MAX_KEEPALIVE_BYTES = 60 * 1024

const sdkUrls = new Set<string>()

export interface BrowserTransportOptions {
  endpoint: string
  ingestKey: string
}

export function isSdkUrl(url: string): boolean {
  return sdkUrls.has(url)
}

export function createBrowserTransport(
  options: BrowserTransportOptions,
): Transport {
  const url = new URL(
    `${options.endpoint.replace(/\/+$/, '')}${INGEST_PATH}`,
    location.href,
  ).href
  sdkUrls.add(url)
  // sendBeacon cannot set headers, so the Ingest Key goes in the URL.
  const beaconUrl = `${url}?ingest_key=${encodeURIComponent(options.ingestKey)}`

  return {
    maxBodyBytes: MAX_KEEPALIVE_BYTES,
    send: async (body) => {
      const response = await fetch(url, {
        method: 'POST',
        headers: {
          'Content-Type': 'application/json',
          'X-O11y-Ingest-Key': options.ingestKey,
        },
        body,
        credentials: 'omit',
        // The browser fails a keepalive request over its quota instead of sending it.
        keepalive: new Blob([body]).size <= MAX_KEEPALIVE_BYTES,
      })
      const retryAfter = response.headers.get('Retry-After')
      return {
        status: response.status,
        ...(retryAfter !== null && { retryAfter }),
      }
    },
    // A string body goes out as text/plain, which needs no CORS preflight.
    beacon: (body) => navigator.sendBeacon(beaconUrl, body),
  }
}
