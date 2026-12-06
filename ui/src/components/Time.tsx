import { formatDate, formatISO } from '../lib/format'

export function Time(props: { value: string, format?: Intl.DateTimeFormatOptions }) {
  return <time datetime={props.value} title={formatISO(props.value)}>{formatDate(props.value, props.format)}</time>
}
