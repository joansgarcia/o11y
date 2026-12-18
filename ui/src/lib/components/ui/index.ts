import { Tabs as BitsTabs } from 'bits-ui'
import Button from './button/Button.svelte'
import Input from './input/Input.svelte'
import TabsContent from './tabs/Content.svelte'
import TabsList from './tabs/List.svelte'
import TabsTrigger from './tabs/Trigger.svelte'

const Tabs = {
  Root: BitsTabs.Root,
  List: TabsList,
  Trigger: TabsTrigger,
  Content: TabsContent,
}

export { Button, Input, Tabs }
