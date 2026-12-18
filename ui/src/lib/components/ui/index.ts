import { Tabs as BitsTabs } from 'bits-ui'
import Button from './button/Button.svelte'
import Checkbox from './checkbox/Checkbox.svelte'
import Chip from './chip/Chip.svelte'
import Level from './chip/Level.svelte'
import Input from './input/Input.svelte'
import Nav from './nav/Nav.svelte'
import NavLink from './nav/NavLink.svelte'
import PasswordInput from './password-input/PasswordInput.svelte'
import Select from './select/Select.svelte'
import TabsContent from './tabs/Content.svelte'
import TabsList from './tabs/List.svelte'
import TabsTrigger from './tabs/Trigger.svelte'

const Tabs = {
  Root: BitsTabs.Root,
  List: TabsList,
  Trigger: TabsTrigger,
  Content: TabsContent,
}

export { Button, Checkbox, Chip, Input, Level, Nav, NavLink, PasswordInput, Select, Tabs }
