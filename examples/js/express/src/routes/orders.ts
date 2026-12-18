import { o11y } from '@geto11y/node'
import { Router } from 'express'

export const ordersRouter: Router = Router()

ordersRouter.get('/orders/:id', (req) => {
  o11y.setUser({
    id: String(req.query.user ?? 'anonymous'),
  })
  throw new Error(`order ${req.params.id} is corrupted`)
})
