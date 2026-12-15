import type { ErrorRequestHandler, NextFunction, Request, RequestHandler, Response } from 'express'
import { o11y } from '@geto11y/node'

export interface ExpressApp {
  use: (handler: RequestHandler) => unknown
}

export function setup(app: ExpressApp): void {
  app.use(scopeRequest)
}

export function o11yErrorHandler(): ErrorRequestHandler {
  return (err: unknown, req: Request, _res: Response, next: NextFunction) => {
    o11y.captureException(err, {
      handled: false,
      tags: {
        route: routeOf(req),
      },
    })
    next(err)
  }
}

function scopeRequest(req: Request, _res: Response, next: NextFunction): void {
  o11y.withScope(() => {
    o11y.setRequest({ method: req.method, url: req.originalUrl.split('?', 1)[0] ?? '' })
    next()
  })
}

function routeOf(req: Request): string {
  const path: unknown = req.route?.path
  return typeof path === 'string'
    ? `${req.method} ${req.baseUrl}${path}`
    : `${req.method} unmatched`
}
