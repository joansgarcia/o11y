# @geto11y/express

## 0.2.0

### Minor Changes

- 8a3646b: Add `asyncHandler()` so rejected `async` routes reach the error handler in Express 4, and a README.

## 0.1.0

### Minor Changes

- 50c2c37: New package `@geto11y/express`: `setup(app)` isolates each request in its own scope and fills its `request`, and `o11yErrorHandler()` captures what a route throws as an Event with `handled: false` and the `route` tag.
