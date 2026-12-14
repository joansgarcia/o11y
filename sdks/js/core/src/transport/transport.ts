export interface TransportResponse {
  status: number
  retryAfter?: string
}

export interface Transport {
  send: (body: string) => Promise<TransportResponse>
  maxBodyBytes?: number
  beacon?: (body: string) => boolean
}
