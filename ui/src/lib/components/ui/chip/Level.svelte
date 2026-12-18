<script lang='ts'>
  import type { IssueItem } from '#lib/api.ts'
  import Chip from './Chip.svelte'

  type Props = {
    level: IssueItem['level']
    class?: string
  }

  const { level, class: className }: Props = $props()
</script>

<Chip variant={level} class={['font-mono', className]}>{level}</Chip>
