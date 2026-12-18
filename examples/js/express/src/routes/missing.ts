import { Router } from 'express'

export const missingRouter: Router = Router()

missingRouter.get('/missing', (_req, _res, next) => {
  next(Object.assign(new Error('order not found'), { status: 404 }))
})
