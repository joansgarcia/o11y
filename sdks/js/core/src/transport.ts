export interface TransportResponse {
  status: number
  retryAfter?: string
}

export interface Transport {
  // Rejects when no response arrived: a network failure or a timeout.
  send: (body: string) => Promise<TransportResponse>
  // The most bytes a request can carry. Only an Event that is larger on its own goes over it.
  maxBodyBytes?: number
  // Leaves a body with the runtime, to be sent even if the page goes away.
  // Returns false when the runtime did not take it.
  beacon?: (body: string) => boolean
}
