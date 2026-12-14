---
paths:
  - "**/*.go"
  - "**/go.mod"
  - "**/go.sum"
---

- Prefer to accept interfaces, avoid concrete struct parameters.
- Always keep interfaces small (1-3 methods).
- Prefer to return concrete structs, avoid returning interfaces.
- Always run gofmt and goimports — avoid manual formatting debates.
