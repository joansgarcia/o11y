export function isRecord(value: unknown): value is Record<string, unknown> {
  return typeof value === 'object' && value !== null && !Array.isArray(value)
}

export function asRecord(value: unknown): Record<string, unknown> {
  return isRecord(value)
    ? value
    : {}
}

export function toJsonRecord(value: unknown): Record<string, unknown> | undefined {
  if (!isRecord(value))
    return undefined
  try {
    const parsed: unknown = JSON.parse(JSON.stringify(value))
    return isRecord(parsed)
      ? parsed
      : undefined
  }
  catch {
    return undefined
  }
}

export function byteLength(text: string): number {
  return new TextEncoder().encode(text).length
}
