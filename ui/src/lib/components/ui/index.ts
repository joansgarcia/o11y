import { Tabs as BitsTabs } from 'bits-ui'
import Button from './Button.svelte'
import Checkbox from './Checkbox.svelte'
import Chip from './Chip.svelte'
import ChipLevel from './ChipLevel.svelte'
import Input from './Input.svelte'
import Nav from './Nav.svelte'
import NavLink from './NavLink.svelte'
import PasswordInput from './PasswordInput.svelte'
import Select from './Select.svelte'
import TabsContent from './TabsContent.svelte'
import TabsList from './TabsList.svelte'
import TabsTrigger from './TabsTrigger.svelte'

const Tabs = {
  Root: BitsTabs.Root,
  List: TabsList,
  Trigger: TabsTrigger,
  Content: TabsContent,
}

export {
  Button,
  Checkbox,
  Chip,
  ChipLevel,
  Input,
  Nav,
  NavLink,
  PasswordInput,
  Select,
  Tabs,
}
