const CIRCULAR = '[Circular]'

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
    const parsed: unknown = JSON.parse(stringify(value) ?? 'null')
    return isRecord(parsed)
      ? parsed
      : undefined
  }
  catch {
    return undefined
  }
}

// JSON.stringify throws on a cycle and on a BigInt; both go out as text.
export function stringify(value: unknown): string | undefined {
  const ancestors: unknown[] = []
  return JSON.stringify(value, function (this: unknown, _key: string, child: unknown): unknown {
    if (typeof child === 'bigint')
      return child.toString()
    if (typeof child !== 'object' || child === null)
      return child
    while (ancestors.length > 0 && ancestors.at(-1) !== this) ancestors.pop()
    if (ancestors.includes(child))
      return CIRCULAR
    ancestors.push(child)
    return child
  })
}

export function byteLength(text: string): number {
  return new TextEncoder().encode(text).length
}
