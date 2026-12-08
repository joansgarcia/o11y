export interface TransportResponse {
  status: number
  retryAfter?: string
}

export interface Transport {
  // Rejects when no response arrived: a network failure or a timeout.
  send: (body: string) => Promise<TransportResponse>
}
