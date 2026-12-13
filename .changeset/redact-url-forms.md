---
'@geto11y/core': patch
'@geto11y/node': patch
'@geto11y/browser': patch
---

Redact the sensitive values of a URL that were sent as they were: the parameters of its fragment (`#access_token=…`), those of a URL inside another (`?next=/cart?token=…`, encoded or not), and the `user:pass@` of a URL without a scheme.
