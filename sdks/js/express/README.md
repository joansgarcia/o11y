# @geto11y/express

Captura los errores de tus rutas de Express 4 y 5 con o11y.

## Instalación

```sh
npm install @geto11y/express @geto11y/node
```

## Uso

El orden importa: `setup` va antes de las rutas y `o11yErrorHandler` después de ellas.

```ts
import { o11yErrorHandler, setup } from '@geto11y/express'
import { o11y } from '@geto11y/node'
import express from 'express'

o11y.init({ endpoint: '...', ingestKey: '...' })

const app = express()

setup(app)

app.get('/orders/:id', (req, res) => {
  throw new Error('boom')
})

app.use(o11yErrorHandler())
```

`o11yErrorHandler` captura el error y llama a `next(err)`, así que tu propio error handler debe ir después.

### `shouldCapture`

Por defecto no se capturan los errores 4xx. `shouldCapture` acepta `true` (todo), `false` (nada) o un array de estados 4xx a capturar además de los demás.

```ts
app.use(
  o11yErrorHandler({
    shouldCapture: [400, 409],
  }),
)
```

## Rutas `async`

Express 5 envía a `next` lo que rechaza una ruta `async`: no necesitas nada más.

Express 4 no lo hace, y el error nunca llega a `o11yErrorHandler`. Envuelve cada ruta `async` con `asyncHandler`:

```ts
import { asyncHandler } from '@geto11y/express'

app.get(
  '/orders/:id',
  asyncHandler(async (req, res) => {
    res.json(await loadOrder(req.params.id))
  }),
)
```
