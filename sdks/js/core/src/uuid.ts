const TIME_BYTES = 6
const VERSION_7 = 0x70
const VARIANT_RFC = 0x80

// A UUID v7 (RFC 9562): 48 bits of Unix time in milliseconds, then random
// bits, so ids sort by the time of their Event.
export function uuidV7(): string {
  const bytes = crypto.getRandomValues(new Uint8Array(16))
  let time = Date.now()
  for (let i = TIME_BYTES - 1; i >= 0; i--) {
    bytes[i] = time % 256
    time = Math.floor(time / 256)
  }
  bytes[6] = (bytes[6]! & 0x0F) | VERSION_7
  bytes[8] = (bytes[8]! & 0x3F) | VARIANT_RFC

  const hex = Array.from(bytes, byte => byte.toString(16).padStart(2, '0')).join('')
  return [
    hex.slice(0, 8),
    hex.slice(8, 12),
    hex.slice(12, 16),
    hex.slice(16, 20),
    hex.slice(20),
  ].join('-')
}
