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

/** Every sparrow.*@1 part and its props, for typed part() and override() calls. */
export interface KitParts {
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
