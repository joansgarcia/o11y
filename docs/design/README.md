# Design

Reference material for the UI. The source of truth for tokens, type, measures and component rules is `DESIGN.md` at the repo root.

- `screens.md`: how each screen is composed.
- `reference/`: the approved mockups, one folder per screen (`index.html`, light and dark where both exist), plus `design-system.md` and the component sheet in `reference/components/`. Open them in a browser to see the target. They are static references: not served, not imported, and they load their own fonts and scripts from the network, which the app itself must never do. Read them for values and decisions, not to copy markup or classes. Their logos are not final; the official logos are in `docs/brand/`.

Mockups or screenshots added later go in `reference/<screen>/` and are linked from `screens.md`.
