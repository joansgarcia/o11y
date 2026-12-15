---
'@geto11y/express': minor
---

New package `@geto11y/express`: `setup(app)` isolates each request in its own scope and fills its `request`, and `o11yErrorHandler()` captures what a route throws as an Event with `handled: false` and the `route` tag.
