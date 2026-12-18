import type { Express } from 'express'
import { missingRouter } from './missing.ts'
import { ordersRouter } from './orders.ts'

export function mountRoutes(app: Express, origin: string): void {
  app.get('/', (_req, res) => {
    res.type('text').send(describeRoutes(origin))
  })
  app.use(ordersRouter)
  app.use(missingRouter)
}

export function describeRoutes(origin: string): string {
  return [
    `${origin}/orders/7?user=42\n  throws in a sync route: an Event with a User and the route tag`,
    `${origin}/missing\n  a 404: not captured by default`,
  ].join('\n')
}
