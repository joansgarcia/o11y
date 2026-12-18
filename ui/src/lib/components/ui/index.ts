import { Tabs as BitsTabs } from 'bits-ui'
import Button from './Button.svelte'
import Checkbox from './Checkbox.svelte'
import Chip from './Chip.svelte'
import ChipLevel from './ChipLevel.svelte'
import Dialog from './Dialog.svelte'
import FilterChip from './FilterChip.svelte'
import Input from './Input.svelte'
import Nav from './Nav.svelte'
import NavLink from './NavLink.svelte'
import PasswordInput from './PasswordInput.svelte'
import Select from './Select.svelte'
import Table from './Table.svelte'
import TabsContent from './TabsContent.svelte'
import TabsList from './TabsList.svelte'
import TabsTrigger from './TabsTrigger.svelte'
import { notify } from './toast.ts'
import Toaster from './Toaster.svelte'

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
  Dialog,
  FilterChip,
  Input,
  Nav,
  NavLink,
  notify,
  PasswordInput,
  Select,
  Table,
  Tabs,
  Toaster,
}
