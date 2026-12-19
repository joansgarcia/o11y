import { Tabs as BitsTabs } from 'bits-ui'
import Alert from './Alert.svelte'
import Breadcrumb from './Breadcrumb.svelte'
import Button from './Button.svelte'
import Checkbox from './Checkbox.svelte'
import Chip from './Chip.svelte'
import ChipLevel from './ChipLevel.svelte'
import Dialog from './Dialog.svelte'
import EmptyState from './EmptyState.svelte'
import FilterChip from './FilterChip.svelte'
import Input from './Input.svelte'
import Link from './Link.svelte'
import Modal from './Modal.svelte'
import Nav from './Nav.svelte'
import NavLink from './NavLink.svelte'
import Pagination from './Pagination.svelte'
import PasswordInput from './PasswordInput.svelte'
import Select from './Select.svelte'
import StatusDot from './StatusDot.svelte'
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
  Alert,
  Breadcrumb,
  Button,
  Checkbox,
  Chip,
  ChipLevel,
  Dialog,
  EmptyState,
  FilterChip,
  Input,
  Link,
  Modal,
  Nav,
  NavLink,
  notify,
  Pagination,
  PasswordInput,
  Select,
  StatusDot,
  Table,
  Tabs,
  Toaster,
}
