import { createSubscriber } from 'svelte/reactivity'

const tickMs = 60 * 1000

// One timer serves every reader, and only while something on screen reads
// the time.
const follow = createSubscriber((update) => {
  const timer = setInterval(update, tickMs)
  return () => clearInterval(timer)
})

// now is Date.now() for markup and deriveds, which it runs again every minute.
export function now(): number {
  follow()
  return Date.now()
}
