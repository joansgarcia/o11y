---
'@geto11y/core': minor
'@geto11y/node': minor
---

`captureException` accepts `handled` in its context, so an integration can send Events with `handled: false`. It stays `true` by default and the `mechanism` stays `manual`.
