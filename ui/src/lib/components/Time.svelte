<script lang='ts'>
  import { formatDate, formatISO } from '../format'

  interface Props {
    value: string
    format?: Intl.DateTimeFormatOptions
  }

  const { value, format }: Props = $props()
</script>

<time datetime={value} title={formatISO(value)}>{formatDate(value, format)}</time>
