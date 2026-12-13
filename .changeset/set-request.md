---
'@geto11y/core': minor
'@geto11y/node': minor
'@geto11y/browser': minor
---

Add `o11y.setRequest({ url, method })`, which fills the `request` of the Events captured after it. In `@geto11y/node`, call it inside `o11y.withScope` to keep it to one request. The query string is sent with its sensitive values redacted, and a `url` over 2048 characters is cut. `o11y.setRequest(null)` clears it.
