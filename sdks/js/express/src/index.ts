import type {
  ErrorRequestHandler,
  NextFunction,
  Request,
  RequestHandler,
  Response,
} from 'express'
import { o11y } from '@geto11y/node'

export interface ExpressApp {
  use: (handler: RequestHandler) => unknown
}

export interface ErrorHandlerOptions {
  shouldCapture?: boolean | number[]
}

export function setup(app: ExpressApp): void {
  app.use(scopeRequest)
}

export function asyncHandler(
  handler: (req: Request, res: Response, next: NextFunction) => unknown,
): RequestHandler {
  return (req, res, next) => {
    try {
      Promise.resolve(handler(req, res, next)).catch(next)
    } catch (err) {
      next(err)
    }
  }
}

export function o11yErrorHandler(
  options: ErrorHandlerOptions = {},
): ErrorRequestHandler {
  const shouldCapture = criterionOf(options.shouldCapture)
  return (err: unknown, req: Request, _res: Response, next: NextFunction) => {
    if (shouldCapture(err)) {
      o11y.captureException(err, {
        handled: false,
        tags: {
          route: routeOf(req),
        },
      })
    }
    next(err)
  }
}

function scopeRequest(req: Request, _res: Response, next: NextFunction): void {
  o11y.withScope(() => {
    o11y.setRequest({
      method: req.method,
      url: req.originalUrl.split('?', 1)[0] ?? '',
    })
    next()
  })
}

function routeOf(req: Request): string {
  const path: unknown = req.route?.path
  return typeof path === 'string'
    ? `${req.method} ${req.baseUrl}${path}`
    : `${req.method} unmatched`
}

function criterionOf(option: unknown): (err: unknown) => boolean {
  if (option === undefined) return isNotClientError
  if (!isShouldCapture(option))
    throw new TypeError(
      'shouldCapture must be a boolean or an array of status codes',
    )
  if (typeof option === 'boolean') return () => option
  return (err) => {
    const status = statusOf(err)
    return (
      isNotClientError(err) || (status !== undefined && option.includes(status))
    )
  }
}

function isShouldCapture(value: unknown): value is boolean | number[] {
  return (
    typeof value === 'boolean' ||
    (Array.isArray(value) && value.every((item) => typeof item === 'number'))
  )
}

function isNotClientError(err: unknown): boolean {
  const status = statusOf(err)
  return status === undefined || status < 400 || status >= 500
}

function statusOf(err: unknown): number | undefined {
  if (typeof err !== 'object' || err === null) return undefined
  const { status, statusCode } = err as {
    status?: unknown
    statusCode?: unknown
  }
  const value = typeof status === 'number' ? status : statusCode
  return typeof value === 'number' ? value : undefined
}
