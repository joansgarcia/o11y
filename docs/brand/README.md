# Brand

The two official o11y logos. These SVGs are the source of truth; do not redraw them, change their geometry or add colors. The name in running text stays lowercase "o11y".

| Logo                                    | Use                                                                                              |
| --------------------------------------- | ------------------------------------------------------------------------------------------------ |
| **Wordmark** (`o11y`, viewBox 39x21)    | Default. README, docs, social, and the app's top bar and auth screens as those screens adopt it. |
| **Compact mark** (`o11`, viewBox 32x32) | Only where the wordmark does not fit: favicon, app and touch icons.                              |

## Rules

- **Color:** `#25272d` on light backgrounds, `#edeef0` on dark ones. In the app use the `currentColor` files so the logo follows `ink`. Never a state color, a gradient or a shadow.
- **Size:** wordmark at least 21px high.
- **Clear space:** at least 8px on every side.
- **Never** stretch, rotate, outline or recolor.

## Files

| File                                                                  | Use                                                                |
| --------------------------------------------------------------------- | ------------------------------------------------------------------ |
| `o11y-wordmark.svg`                                                   | Wordmark with `currentColor`. Reference; the app has its own copy.  |
| `o11y-mark.svg`                                                       | Compact mark with `currentColor`. Reference; the app has its own.  |
| `o11y-wordmark-on-light.svg`, `o11y-wordmark-on-dark.svg`             | Wordmark with a fixed color, for the README, social and documents. |
| `o11y-mark-on-light.svg`, `o11y-mark-on-dark.svg`                     | Compact mark with a fixed color, for the same uses.                |
| `png/o11y-wordmark-on-light.png`, `png/o11y-wordmark-on-dark.png`     | Wordmark, 312x168 (8x), transparent.                               |
| `png/o11y-mark-on-light-512.png`, `-1024.png`, and the `on-dark` pair | Compact mark, 512x512 and 1024x1024, transparent.                  |

The icons the app serves are not here: they live in `ui/static/assets/` (`favicon.svg`, `favicon.ico`, `apple-touch-icon.png`) and are served under `/assets/`. The PNGs are rendered from the fixed-color SVGs with `resvg`.
