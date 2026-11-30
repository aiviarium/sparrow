// Props of the sparrow.*@1 parts (spec/ui.md section 3).

import type { JSX } from '@solidjs/web';
import type { FieldSpec } from './fields.js';
import type { MenuItem, Tone } from './nav.js';

export type Size = 'sm' | 'md';
export type Variant = 'default' | 'primary' | 'danger' | 'ghost';

export interface IconProps {
  name: string;
  size?: Size;
}

export interface ButtonProps {
  children?: JSX.Element;
  icon?: string;
  variant?: Variant;
  size?: Size;
  busy?: boolean;
  disabled?: boolean;
  type?: 'button' | 'submit';
  title?: string;
  onClick?: (ev: MouseEvent) => void;
}

export interface IconButtonProps {
  icon: string;
  label: string;
  variant?: Variant;
  size?: Size;
  busy?: boolean;
  disabled?: boolean;
  /** A shortcut such as "mod+r", shown in the tooltip; it does not bind the keys. */
  shortcut?: string;
  onClick?: (ev: MouseEvent) => void;
}

export interface MenuProps {
  items: MenuItem[];
  label?: string;
  icon?: string;
}

export interface BadgeProps {
  children: JSX.Element;
  tone?: Tone;
}

export interface StateProps {
  tone: Tone;
  children: JSX.Element;
}

export interface CalloutProps {
  tone?: Tone;
  title?: JSX.Element;
  children?: JSX.Element;
  actions?: JSX.Element;
}

export interface EmptyProps {
  title: JSX.Element;
  children?: JSX.Element;
  icon?: string;
  actions?: JSX.Element;
}

export interface StatProps {
  label: JSX.Element;
  value: JSX.Element;
  hint?: JSX.Element;
  tone?: Tone;
}

export interface PropsItem {
  label: JSX.Element;
  value: JSX.Element;
  mono?: boolean;
}

export interface PropsProps {
  items: PropsItem[];
}

export interface RowItem {
  id: string;
  label: JSX.Element;
  sub?: JSX.Element;
  icon?: string;
  tone?: Tone;
  end?: JSX.Element;
  onOpen?: () => void;
  menu?: MenuItem[];
}

export interface RowsProps {
  items: RowItem[];
  empty?: JSX.Element;
}

export interface Column<R> {
  key: string;
  title: string;
  spec?: FieldSpec;
  value?: (row: R) => unknown;
  render?: (row: R) => JSX.Element;
  sortable?: boolean;
  align?: 'start' | 'end';
  width?: string;
}

export interface Sort {
  key: string;
  dir: 'asc' | 'desc';
}

export interface TableProps<R = any> {
  rows: readonly R[];
  key: (row: R) => string;
  columns: Column<R>[];
  onOpen?: (row: R) => void;
  menu?: (row: R) => MenuItem[];
  selected?: string[];
  onSelect?: (keys: string[]) => void;
  sort?: Sort;
  /** A third press on a sorted column clears the sort, which passes undefined. */
  onSort?: (sort: Sort | undefined) => void;
  /** Rows can be dragged (or moved with the arrow keys on their handle) into a new order, while no sort is active. */
  onReorder?: (keys: string[]) => void;
  empty?: JSX.Element;
}

export interface ValueProps {
  spec: FieldSpec;
  value: unknown;
}

export interface FieldProps {
  label: JSX.Element;
  help?: JSX.Element;
  error?: JSX.Element;
  required?: boolean;
  for?: string;
  /** The control sits before its label, on one row, as for a switch. */
  inline?: boolean;
  children: JSX.Element;
}

export interface ControlProps<V = any> {
  id: string;
  spec: FieldSpec;
  value: V;
  onChange: (value: V) => void;
  invalid?: boolean;
}

export interface FormProps {
  fields: FieldSpec[];
  value?: Record<string, unknown>;
  onSubmit: (value: Record<string, unknown>) => void | Promise<void>;
  submit?: string;
  problems?: Record<string, string>;
  onChange?: (value: Record<string, unknown>) => void;
}

export interface DialogProps {
  open: boolean;
  onClose: () => void;
  title: JSX.Element;
  description?: JSX.Element;
  size?: 'sm' | 'md' | 'lg';
  footer?: JSX.Element;
  children?: JSX.Element;
}

export interface FlowStep {
  id: string;
  label: string;
}

/** A full-window flow of steps, such as making something: its own screen until it is done or left. */
export interface FlowProps {
  open: boolean;
  /** Leaves the flow: the close button and Esc. */
  onClose: () => void;
  /** The flow's name, in its bar. */
  title: JSX.Element;
  /** The steps, for the progress line; `step` is the current one's id. */
  steps?: FlowStep[];
  step?: string;
  /** This step's heading and text, above its content. */
  heading?: JSX.Element;
  description?: JSX.Element;
  /** Goes a step back; without it there is no Back button. */
  onBack?: () => void;
  /** The close button's label, default Cancel (Close once the work is done, say). */
  closeLabel?: string;
  /** The step's buttons, under it. */
  footer?: JSX.Element;
  /**
   * How wide the step's column is: sm 400px, md 640px (default), lg 880px. full fills the window below the bar, for
   * a flow whose content is a surface of its own, such as a remote desktop or a map.
   */
  size?: 'sm' | 'md' | 'lg' | 'full';
  children?: JSX.Element;
}

export interface ConfirmRequest {
  title: string;
  body?: string;
  confirm?: string;
  danger?: boolean;
}

export interface ConfirmProps extends ConfirmRequest {
  onResult: (ok: boolean) => void;
}

export interface PromptRequest {
  title: string;
  body?: string;
  field: FieldSpec;
  value?: unknown;
  confirm?: string;
}

export interface PromptProps extends PromptRequest {
  onResult: (value: unknown) => void;
}

export interface ToastOptions {
  title: string;
  description?: string;
  tone?: Tone;
  /** Milliseconds; 0 keeps it until dismissed. Default 5000, and at least 8000 with an action. */
  duration?: number;
  action?: { label: string; run: () => void };
}

export interface Toast extends ToastOptions {
  id: number;
}

export interface ToastsProps {
  items: readonly Toast[];
  dismiss: (id: number) => void;
}

// ---------- primitives (kit/primitives.tsx) ----------

/** A colour that tells things apart and means nothing: the --sp-hue-* tokens. */
export type Hue = 'sky' | 'teal' | 'mint' | 'amber' | 'ember' | 'rose' | 'orchid';

export interface TooltipProps {
  /** The hint: plain text, since a tooltip can't be focused. */
  content: JSX.Element;
  /** The trigger, drawn with the props it needs spread onto its element. */
  children: (trigger: Record<string, unknown>) => JSX.Element;
  /** A shortcut such as "mod+k", shown after the hint and set as the trigger's aria-keyshortcuts. */
  shortcut?: string;
  side?: 'top' | 'right' | 'bottom' | 'left';
  /** "label" when the hint is the trigger's name (an icon button), else it describes the trigger. */
  type?: 'label' | 'description';
}

export interface InfoTipProps {
  /** What the tip says. */
  children: JSX.Element;
  /** The button's name. Default "More information". */
  label?: string;
}

export interface AvatarProps {
  /** Whose it is: the initials and the accessible name. */
  name: string;
  /** A picture; the initials show until it loads, and if it fails. */
  src?: string;
  /** 16, 20, 28 (default) or 36px. */
  size?: 'xs' | 'sm' | 'md' | 'lg';
  /** A circle for a person (default), a rounded square for anything else: an agent, a service. */
  kind?: 'person' | 'thing';
  /** The colour of the initials; by default one picked from the name. */
  hue?: Hue;
  /** Leaves the avatar out of the accessibility tree, when a name next to it says who it is. */
  decorative?: boolean;
}

export interface AvatarStackProps {
  people: { name: string; src?: string }[];
  /** How many to show before a +N. Default 4. */
  max?: number;
  size?: 'xs' | 'sm' | 'md';
}

export interface IdenticonProps {
  /** What the image is drawn from: the same seed always draws the same image. */
  seed: string;
  /** 16px (default) or 24px. */
  size?: 'sm' | 'md';
  /** Names the image; without it the image is decorative. */
  label?: string;
}

export interface CountProps {
  value: number;
  /** Above this it shows max+. Default 99. */
  max?: number;
  tone?: Tone;
}

export interface ChipProps {
  children: JSX.Element;
  icon?: string;
  hue?: Hue;
  /** Draws a remove button; the chip's text names it ("Remove ci"). */
  onRemove?: () => void;
  disabled?: boolean;
}

export interface StatusDotProps {
  tone: Tone;
  /** Names the dot when no text next to it says the status. */
  label?: string;
  /** A soft pulse, for something live or under way. */
  pulse?: boolean;
}

export interface KbdProps {
  /** A shortcut such as "mod+k" or "shift+?", drawn for this platform (⌘K on a Mac, Ctrl+K elsewhere). */
  keys?: string;
  /** Text drawn as it is, instead of `keys`. */
  children?: JSX.Element;
}

export interface TruncateProps {
  text: string;
  /** Keep the end too: "sha256:3f9a…c1d2" for ids and paths. */
  middle?: boolean;
  /** Lines before the ellipsis, for text that wraps. Default 1. */
  lines?: number;
  mono?: boolean;
}

export interface SkeletonProps {
  /** A line of text (default), a block, or a circle. */
  shape?: 'text' | 'block' | 'circle';
  /** Lines of text to draw. Default 1. */
  lines?: number;
  /** A CSS length, for a block or a circle. */
  width?: string;
  height?: string;
}

export interface SpinnerProps {
  size?: 'sm' | 'md' | 'lg';
  /** What is under way, read out. Default "Loading". */
  label?: string;
}

export interface ProgressProps {
  /** How far; null while it is under way but how far is unknown. */
  value: number | null;
  max?: number;
  label?: JSX.Element;
  /** Shows the value as a percentage next to the label. */
  showValue?: boolean;
  tone?: Tone;
}

/** Every sparrow.*@1 part and its props, for typed part() and override() calls. */
export interface KitParts {
  'sparrow.tooltip@1': TooltipProps;
  'sparrow.info-tip@1': InfoTipProps;
  'sparrow.avatar@1': AvatarProps;
  'sparrow.avatar-stack@1': AvatarStackProps;
  'sparrow.identicon@1': IdenticonProps;
  'sparrow.count@1': CountProps;
  'sparrow.chip@1': ChipProps;
  'sparrow.status-dot@1': StatusDotProps;
  'sparrow.kbd@1': KbdProps;
  'sparrow.truncate@1': TruncateProps;
  'sparrow.skeleton@1': SkeletonProps;
  'sparrow.spinner@1': SpinnerProps;
  'sparrow.progress@1': ProgressProps;
  'sparrow.icon@1': IconProps;
  'sparrow.button@1': ButtonProps;
  'sparrow.icon-button@1': IconButtonProps;
  'sparrow.menu@1': MenuProps;
  'sparrow.badge@1': BadgeProps;
  'sparrow.state@1': StateProps;
  'sparrow.callout@1': CalloutProps;
  'sparrow.empty@1': EmptyProps;
  'sparrow.stat@1': StatProps;
  'sparrow.props@1': PropsProps;
  'sparrow.rows@1': RowsProps;
  'sparrow.table@1': TableProps;
  'sparrow.value@1': ValueProps;
  'sparrow.field@1': FieldProps;
  'sparrow.form@1': FormProps;
  'sparrow.dialog@1': DialogProps;
  'sparrow.flow@1': FlowProps;
  'sparrow.confirm@1': ConfirmProps;
  'sparrow.prompt@1': PromptProps;
  'sparrow.toasts@1': ToastsProps;
  'sparrow.field.text@1': ControlProps<string>;
  'sparrow.field.longtext@1': ControlProps<string>;
  'sparrow.field.number@1': ControlProps<number | undefined>;
  'sparrow.field.boolean@1': ControlProps<boolean>;
  'sparrow.field.enum@1': ControlProps<string>;
  'sparrow.field.secret@1': ControlProps<string>;
  'sparrow.field.date@1': ControlProps<string>;
  'sparrow.field.datetime@1': ControlProps<Date | undefined>;
  'sparrow.field.bytes@1': ControlProps<number | undefined>;
  'sparrow.field.tags@1': ControlProps<string[]>;
  'sparrow.field.json@1': ControlProps<unknown>;
}
