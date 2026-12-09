export function truncateCodePoints(text: string, max: number): string {
  if (text.length <= max)
    return text
  return Array.from(text).slice(0, max).join('')
}
