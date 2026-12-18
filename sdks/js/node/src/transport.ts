import type { Transport, TransportResponse } from '@geto11y/core'
import { Buffer } from 'node:buffer'
import { request as httpRequest } from 'node:http'
import { request as httpsRequest } from 'node:https'

const INGEST_PATH = '/api/ingest/events'
const DEFAULT_TIMEOUT_MS = 5000

const sdkRequests = new WeakSet<object>()

export interface HttpTransportOptions {
  endpoint: string
  ingestKey: string
  timeoutMs?: number | undefined
}

export function isSdkRequest(request: object): boolean {
  return sdkRequests.has(request)
}

export function createHttpTransport(options: HttpTransportOptions): Transport {
  const url = new URL(`${options.endpoint.replace(/\/+$/, '')}${INGEST_PATH}`)
  const timeoutMs = options.timeoutMs ?? DEFAULT_TIMEOUT_MS
  const request = url.protocol === 'https:' ? httpsRequest : httpRequest

  return {
    send: (body) =>
      new Promise<TransportResponse>((resolve, reject) => {
        const req = request(
          url,
          {
            method: 'POST',
            headers: {
              'Content-Type': 'application/json',
              'Content-Length': Buffer.byteLength(body),
              'X-O11y-Ingest-Key': options.ingestKey,
            },
          },
          (res) => {
            res.resume()
            res.on('error', reject)
            res.on('end', () => {
              const retryAfter = res.headers['retry-after']
              resolve({
                status: res.statusCode ?? 0,
                ...(retryAfter !== undefined && { retryAfter }),
              })
            })
          },
        )
        sdkRequests.add(req)
        const timer = setTimeout(
          () => req.destroy(new Error(`no response after ${timeoutMs} ms`)),
          timeoutMs,
        )
        timer.unref()
        req.on('close', () => clearTimeout(timer))
        // Without this listener a failed request would throw and take the process down.
        req.on('error', reject)
        req.end(body)
      }),
  }
}
