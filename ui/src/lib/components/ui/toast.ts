import { toast } from 'svelte-sonner'
import Toast from './Toast.svelte'

const DURATION_MS = 8000

export function notify(message: string) {
  return toast.custom(Toast, {
    componentProps: { message },
    duration: DURATION_MS,
  })
}
