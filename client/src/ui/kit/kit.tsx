/// <reference lib="dom" />
// The fallback: a default for every sparrow.*@1 part (spec/ui.md section 3), on the sp-* stylesheet.

import { For, Show, createComponent, createEffect, createMemo, onCleanup, createSignal, createUniqueId, untrack, type Component } from 'solid-js';
import { Dynamic, Portal, type JSX } from '@solidjs/web';
import { Dialog as DialogRoot, DialogBackdrop, DialogContent, DialogDescription, DialogTitle } from '@ui-sdk/solid/dialog';
import { MenuContent, MenuItem as MenuEntry, Menu as MenuRoot, MenuTrigger } from '@ui-sdk/solid/menu';
import { AlertDialog, AlertDialogBackdrop, AlertDialogClose, AlertDialogContent, AlertDialogDescription, AlertDialogTitle } from '@ui-sdk/solid/alert-dialog';
import {
  createToaster,
  Toast as ToastPart,
  ToastAction,
  ToastClose,
  ToastDescription,
  ToastRegion,
  ToastTitle,
  type ToastData,
  type ToastType,
} from '@ui-sdk/solid/toast';
import { ICONS } from '../common.js';
import { FIELD_KINDS, JsonText, titleOf, validate, type FieldSpec } from './fields.js';
import type { Tone } from './nav.js';
import { cell } from './cell.js';
import { PART_NAME } from './parts.js';
import { sheetOr } from './phone.js';
import { root } from './root.js';
import type { Choice, ControlProps, FlowProps, KitParts, Sort, Toast, ToastOptions } from './types.js';
import { def } from './def.js';
import { Tooltip } from './primitives.js';
import { Checkbox, DatePicker, NumberField, PasswordInput, Segmented, Select, Slider, Switch, TagInput, TextArea, TextField, TimeInput } from './controls.js';

// ---------------------------------------------------------------------------------------------------------------
// Icons and buttons
// ---------------------------------------------------------------------------------------------------------------

const iconPaths = (name: string): string => ICONS[name] ?? '';

export const Icon = def('sparrow.icon@1', (p) => (
  <svg class={['sp-icon', { 'sp-icon--sm': p.size === 'sm' }]} data-part="icon" data-icon={p.name} viewBox="0 0 24 24" aria-hidden="true" innerHTML={iconPaths(p.name)} />
));

const variantClass = (v: string | undefined) => ({
  'sp-btn--primary': v === 'primary',
  'sp-btn--danger': v === 'danger',
  'sp-btn--ghost': v === 'ghost',
});

export const Button = def('sparrow.button@1', (p) => (
  <button
    type={p.type ?? 'button'}
    class={['sp-btn', variantClass(p.variant), { 'sp-btn--sm': p.size === 'sm' }]}
    data-part="button"
    data-variant={p.variant ?? 'default'}
    data-size={p.size ?? 'md'}
    data-busy={p.busy ? '' : undefined}
    disabled={p.disabled || p.busy}
    aria-busy={p.busy ? 'true' : undefined}
    title={p.title}
    onClick={(ev) => p.onClick?.(ev)}
  >
    <Show when={p.busy} fallback={<Show when={p.icon}>{(n) => <Icon name={n()} size="sm" />}</Show>}>
      <span class="sp-spinner sp-spinner--sm" />
    </Show>
    {p.children}
  </button>
));

// The label is the button's name and its tooltip, so an icon is never left unexplained to a mouse.
export const IconButton = def('sparrow.icon-button@1', (p) => (
  <Tooltip content={p.label} type="label" shortcut={p.shortcut}>
    {(t) => (
      <button
        {...t}
        type="button"
        class={['sp-icon-btn', { 'sp-icon-btn--danger': p.variant === 'danger', 'sp-icon-btn--sm': p.size === 'sm' }]}
        data-part="icon-button"
        data-variant={p.variant ?? 'default'}
        data-size={p.size ?? 'md'}
        data-busy={p.busy ? '' : undefined}
        aria-label={p.label}
        disabled={p.disabled || p.busy}
        onClick={(ev) => p.onClick?.(ev)}
      >
        <Show when={p.busy} fallback={<Icon name={p.icon} size={p.size} />}>
          <span class="sp-spinner sp-spinner--sm" />
        </Show>
      </button>
    )}
  </Tooltip>
));

export const Menu = def('sparrow.menu@1', (p) => (
  // The item runs once the menu has closed, so a dialog it opens does not appear under the closing menu.
  <MenuRoot presentation={sheetOr('popover')} onAction={(value: string) => setTimeout(() => p.items[Number(value)]?.run(), 0)}>
    <MenuTrigger
      render={(t: Record<string, unknown>) => (
        <button {...t} type="button" class="sp-icon-btn" data-part="menu" aria-label={p.label ?? 'More actions'} title={p.label ?? 'More actions'}>
          <Icon name={p.icon ?? 'more'} />
        </button>
      )}
    />
    <MenuContent class="sp-ui sp-menu" sideOffset={4} aria-label={p.label ?? 'Actions'}>
      <For each={p.items}>
        {(item, i) => (
          <MenuEntry
            value={String(i())}
            label={item.label}
            disabled={item.disabled}
            destructive={item.danger}
            class={['sp-menu__item', { 'sp-menu__item--danger': item.danger }]}
          >
            <Show when={item.icon}>{(n) => <Icon name={n()} size="sm" />}</Show>
            <span>{item.label}</span>
          </MenuEntry>
        )}
      </For>
    </MenuContent>
  </MenuRoot>
));

// ---------------------------------------------------------------------------------------------------------------
// Status and data
// ---------------------------------------------------------------------------------------------------------------

const BADGE: Record<Tone, string> = { neutral: '', info: 'sp-badge--accent', ok: 'sp-badge--ok', warn: 'sp-badge--warn', danger: 'sp-badge--danger' };
const DOT: Record<Tone, string> = { neutral: 'sp-dot--idle', info: 'sp-dot--live', ok: 'sp-dot--ok', warn: 'sp-dot--warn', danger: 'sp-dot--error' };
const NOTE: Record<Tone, string> = { neutral: '', info: '', ok: 'sp-note--ok', warn: 'sp-note--warn', danger: 'sp-note--danger' };
const NOTE_ICON: Record<Tone, string> = { neutral: 'info', info: 'info', ok: 'check', warn: 'alert', danger: 'alert' };

export const Badge = def('sparrow.badge@1', (p) => <span class={['sp-badge', BADGE[p.tone ?? 'neutral']]} data-part="badge" data-tone={p.tone ?? 'neutral'}>{p.children}</span>);

export const State = def('sparrow.state@1', (p) => (
  <span class="sp-state" data-part="state" data-tone={p.tone}>
    <span class={['sp-dot', DOT[p.tone]]} />
    {p.children}
  </span>
));

export const Callout = def('sparrow.callout@1', (p) => (
  <div class={['sp-note', NOTE[p.tone ?? 'info']]} data-part="callout" data-tone={p.tone ?? 'info'} role={p.tone === 'danger' ? 'alert' : undefined}>
    <Icon name={NOTE_ICON[p.tone ?? 'info']} />
    <div class="sp-note__body">
      <Show when={p.title}>
        <strong class="sp-note__title">{p.title}</strong>
      </Show>
      {p.children}
    </div>
    <Show when={p.actions}>
      <div class="sp-note__actions">{p.actions}</div>
    </Show>
  </div>
));

export const Empty = def('sparrow.empty@1', (p) => (
  <div class="sp-empty" data-part="empty">
    <Show when={p.icon}>{(n) => <Icon name={n()} />}</Show>
    <div class="sp-empty__title">{p.title}</div>
    <Show when={p.children}>
      <div class="sp-empty__text">{p.children}</div>
    </Show>
    <Show when={p.actions}>
      <div class="sp-empty__actions">{p.actions}</div>
    </Show>
  </div>
));

export const Stat = def('sparrow.stat@1', (p) => (
  <div class={['sp-stat', p.tone ? `sp-stat--${p.tone}` : '']} data-part="stat" data-tone={p.tone}>
    <div class="sp-stat__label">{p.label}</div>
    <div class="sp-stat__value">{p.value}</div>
    <Show when={p.hint}>
      <div class="sp-stat__hint">{p.hint}</div>
    </Show>
  </div>
));

export const Props = def('sparrow.props@1', (p) => (
  <dl class="sp-props" data-part="props">
    <For each={p.items}>
      {(item) => (
        <>
          <dt>{item.label}</dt>
          <dd class={{ 'sp-props__plain': !item.mono }}>{item.value}</dd>
        </>
      )}
    </For>
  </dl>
));

export const Rows = def('sparrow.rows@1', (p) => (
  <Show when={p.items.length > 0} fallback={p.empty}>
    <div class="sp-list" data-part="rows" role="list">
      <For each={p.items}>
        {(item) => (
          <div class={['sp-list__row', { 'sp-list__row--open': !!item.onOpen }]} role="listitem" onClick={() => item.onOpen?.()}>
            <Show when={item.icon}>{(n) => <Icon name={n()} />}</Show>
            <Show when={item.tone}>{(t) => <span class={['sp-dot', DOT[t()]]} />}</Show>
            <div class="sp-list__text">
              <Show when={item.onOpen} fallback={<div class="sp-list__name">{item.label}</div>}>
                <button type="button" class="sp-list__name sp-list__open" onClick={(ev) => { ev.stopPropagation(); item.onOpen?.(); }}>
                  {item.label}
                </button>
              </Show>
              <Show when={item.sub}>
                <div class="sp-list__sub">{item.sub}</div>
              </Show>
            </div>
            <Show when={item.end || item.menu?.length}>
              <div class="sp-list__actions" onClick={(ev) => ev.stopPropagation()}>
                {item.end}
                <Show when={item.menu?.length}>
                  <Menu items={item.menu!} label={`Actions for ${typeof item.label === 'string' ? item.label : item.id}`} />
                </Show>
              </div>
            </Show>
          </div>
        )}
      </For>
    </div>
  </Show>
));

const compare = (a: unknown, b: unknown): number => {
  if (a === b) return 0;
  if (a === undefined || a === null) return 1;
  if (b === undefined || b === null) return -1;
  if (a instanceof Date && b instanceof Date) return a.getTime() - b.getTime();
  if (typeof a === 'number' && typeof b === 'number') return a - b;
  if (typeof a === 'boolean' && typeof b === 'boolean') return Number(a) - Number(b);
  return String(a).localeCompare(String(b), undefined, { numeric: true });
};

/** `keys` with `key` moved next to `target`: before it, or after it with `after`. */
export function moveKey(keys: readonly string[], key: string, target: string, after: boolean): string[] {
  if (key === target) return [...keys];
  const out = keys.filter((k) => k !== key);
  const i = out.indexOf(target);
  if (i < 0) return [...keys];
  out.splice(after ? i + 1 : i, 0, key);
  return out;
}

export const Table = def('sparrow.table@1', (p) => {
  const ownSort = cell<Sort | undefined>(undefined);
  const sort = () => p.sort ?? ownSort.get();
  const cellOf = (col: (typeof p.columns)[number], row: any): unknown => (col.value ? col.value(row) : row?.[col.key]);
  const rows = createMemo(() => {
    const s = sort();
    if (!s || p.onSort) return p.rows;
    const col = p.columns.find((c) => c.key === s.key);
    if (!col) return p.rows;
    const out = [...p.rows].sort((a, b) => compare(cellOf(col, a), cellOf(col, b)));
    return s.dir === 'desc' ? out.reverse() : out;
  });
  const selected = createMemo(() => new Set(p.selected ?? []));
  const toggle = (k: string) => {
    const next = new Set(selected());
    if (next.has(k)) next.delete(k);
    else next.add(k);
    p.onSelect?.([...next]);
  };
  const allOn = () => p.rows.length > 0 && p.rows.every((r) => selected().has(p.key(r)));
  const sortBy = (key: string) => {
    const s = sort();
    // Ascending, descending, then back to the rows' own order.
    const next: Sort | undefined = s?.key !== key ? { key, dir: 'asc' } : s.dir === 'asc' ? { key, dir: 'desc' } : undefined;
    if (p.onSort) p.onSort(next);
    else ownSort.set(next);
  };
  // Reordering: a handle per row while no sort is active. The drop target is read in the drop handler, so it lives
  // in a cell (reads are immediate) rather than a signal.
  const reorderable = () => !!p.onReorder && !sort();
  const dragging = cell<string | undefined>(undefined);
  const dropAt = cell<{ key: string; after: boolean } | undefined>(undefined);
  let body: HTMLTableSectionElement | undefined;
  const keys = () => p.rows.map((r) => p.key(r));
  const moveTo = (key: string, target: string, after: boolean) => {
    const next = moveKey(keys(), key, target, after);
    if (next.some((k, i) => k !== keys()[i])) p.onReorder?.(next);
  };
  const endDrag = () => {
    dragging.set(undefined);
    dropAt.set(undefined);
  };
  const onHandleKey = (ev: KeyboardEvent, key: string) => {
    if (ev.key !== 'ArrowUp' && ev.key !== 'ArrowDown') return;
    ev.preventDefault();
    const ks = keys();
    const i = ks.indexOf(key);
    const j = ev.key === 'ArrowUp' ? i - 1 : i + 1;
    if (j < 0 || j >= ks.length) return;
    moveTo(key, ks[j], ev.key === 'ArrowDown');
    // The row's node moves, which can drop focus; put it back on the handle once it has.
    setTimeout(() => body?.querySelector<HTMLElement>(`tr[data-key="${CSS.escape(key)}"] .sp-table__grip`)?.focus(), 0);
  };
  return (
    <Show when={p.rows.length > 0} fallback={p.empty}>
      <table class="sp-table" data-part="table">
        <thead>
          <tr>
            <Show when={reorderable()}>
              <th class="sp-table__drag" aria-label="Order" />
            </Show>
            <Show when={p.onSelect}>
              <th class="sp-table__check">
                <Checkbox
                  ariaLabel="Select all"
                  checked={allOn() ? true : selected().size ? 'mixed' : false}
                  onChange={() => p.onSelect?.(allOn() ? [] : p.rows.map((r) => p.key(r)))}
                />
              </th>
            </Show>
            <For each={p.columns}>
              {(col) => (
                <th
                  style={col.width ? { width: col.width } : undefined}
                  class={{ 'sp-table__end': col.align === 'end' }}
                  aria-sort={sort()?.key === col.key ? (sort()!.dir === 'asc' ? 'ascending' : 'descending') : undefined}
                >
                  <Show when={col.sortable} fallback={col.title}>
                    <button type="button" class="sp-table__sort" onClick={() => sortBy(col.key)}>
                      {col.title}
                      <Show when={sort()?.key === col.key}>
                        <Icon name={sort()!.dir === 'asc' ? 'arrow-up' : 'arrow-down'} size="sm" />
                      </Show>
                    </button>
                  </Show>
                </th>
              )}
            </For>
            <Show when={p.menu}>
              <th class="sp-actions" aria-label="Actions" />
            </Show>
          </tr>
        </thead>
        <tbody ref={body}>
          <For each={rows()} keyed={(r: any) => p.key(r)}>
            {(row) => (
              <tr
                data-key={p.key(row())}
                data-selected={selected().has(p.key(row())) ? '' : undefined}
                data-dragging={dragging.get() === p.key(row()) ? '' : undefined}
                class={{
                  'sp-table__row--open': !!p.onOpen,
                  'sp-table__row--selected': selected().has(p.key(row())),
                  'sp-table__row--dragging': dragging.get() === p.key(row()),
                  'sp-table__row--drop-before': dropAt.get()?.key === p.key(row()) && !dropAt.get()!.after,
                  'sp-table__row--drop-after': dropAt.get()?.key === p.key(row()) && dropAt.get()!.after,
                }}
                onClick={() => p.onOpen?.(row())}
                onDragOver={(ev) => {
                  const from = dragging.peek();
                  if (!from) return;
                  ev.preventDefault();
                  const box = ev.currentTarget.getBoundingClientRect();
                  const at = { key: p.key(row()), after: ev.clientY > box.top + box.height / 2 };
                  const cur = dropAt.peek();
                  if (cur?.key !== at.key || cur.after !== at.after) dropAt.set(at);
                }}
                onDrop={(ev) => {
                  ev.preventDefault();
                  const from = dragging.peek();
                  const at = dropAt.peek();
                  endDrag();
                  if (from && at) moveTo(from, at.key, at.after);
                }}
              >
                <Show when={reorderable()}>
                  <td class="sp-table__drag" onClick={(ev) => ev.stopPropagation()}>
                    <button
                      type="button"
                      class="sp-table__grip"
                      draggable="true"
                      aria-label="Move row (arrow keys)"
                      title="Drag to reorder"
                      onKeyDown={(ev) => onHandleKey(ev, p.key(row()))}
                      onDragStart={(ev) => {
                        dragging.set(p.key(row()));
                        if (ev.dataTransfer) {
                          ev.dataTransfer.effectAllowed = 'move';
                          ev.dataTransfer.setData('text/plain', p.key(row()));
                          const tr = ev.currentTarget.closest('tr');
                          if (tr) ev.dataTransfer.setDragImage(tr, 16, 16);
                        }
                      }}
                      onDragEnd={endDrag}
                    >
                      <Icon name="grip" size="sm" />
                    </button>
                  </td>
                </Show>
                <Show when={p.onSelect}>
                  <td class="sp-table__check" onClick={(ev) => ev.stopPropagation()}>
                    <Checkbox ariaLabel="Select row" checked={selected().has(p.key(row()))} onChange={() => toggle(p.key(row()))} />
                  </td>
                </Show>
                <For each={p.columns}>
                  {(col) => (
                    <td class={{ 'sp-table__end': col.align === 'end' }}>
                      <Show when={col.render} fallback={<Show when={col.spec} fallback={textOf(cellOf(col, row()))}>{(spec) => <Value spec={spec()} value={cellOf(col, row())} />}</Show>}>
                        {(render) => <>{render()(row())}</>}
                      </Show>
                    </td>
                  )}
                </For>
                <Show when={p.menu}>
                  {(menu) => (
                    <td class="sp-actions" onClick={(ev) => ev.stopPropagation()}>
                      <Menu items={menu()(row())} label="Row actions" />
                    </td>
                  )}
                </Show>
              </tr>
            )}
          </For>
        </tbody>
      </table>
    </Show>
  );
});

function textOf(v: unknown): string {
  if (v === undefined || v === null) return '';
  if (v instanceof Date) return v.toLocaleString();
  if (typeof v === 'object') return json(v);
  return String(v);
}

function json(v: unknown, space?: number): string {
  try {
    return JSON.stringify(v, (_k, x: unknown) => (typeof x === 'bigint' ? x.toString() : x instanceof Uint8Array ? `0x${[...x].map((b) => b.toString(16).padStart(2, '0')).join('')}` : x), space) ?? '';
  } catch {
    return String(v);
  }
}

export const Value = def('sparrow.value@1', (p) => {
  const shown = () => {
    const v = p.value;
    const s = p.spec;
    if (v === undefined || v === null || v === '') return <span class="sp-faint">—</span>;
    switch (s.kind) {
      case 'boolean':
        return v ? 'Yes' : 'No';
      case 'secret':
        return '••••••';
      case 'enum': {
        const o = s.options?.find((x) => x.value === v);
        return o?.tone ? <Badge tone={o.tone}>{o.label ?? o.value}</Badge> : (o?.label ?? String(v));
      }
      case 'number':
        return typeof v === 'number' ? `${v.toLocaleString()}${s.unit ? ` ${s.unit}` : ''}` : String(v);
      case 'bytes':
        return typeof v === 'number' ? bytesText(v) : String(v);
      case 'datetime':
        return v instanceof Date ? v.toLocaleString() : String(v);
      case 'tags':
        return Array.isArray(v) ? (
          <span class="sp-chips">
            <For each={v}>{(t) => <span class="sp-tag">{String(t)}</span>}</For>
          </span>
        ) : String(v);
      case 'json':
        return <code class="sp-mono">{json(v)}</code>;
      default:
        return typeof v === 'string' ? v : textOf(v);
    }
  };
  return <span class={{ 'sp-mono': !!p.spec.mono }}>{shown()}</span>;
});

// ---------------------------------------------------------------------------------------------------------------
// Fields and forms
// ---------------------------------------------------------------------------------------------------------------

export const Field = def('sparrow.field@1', (p) => {
  const label = () => (
    <label class="sp-field__label" for={p.for} id={p.for ? labelIdOf(p.for) : undefined}>
      {p.label}
      <Show when={p.required}>
        <span class="sp-field__required" aria-hidden="true">
          {' *'}
        </span>
      </Show>
    </label>
  );
  const notes = () => (
    <>
      <Show when={p.error}>
        <div class="sp-field__error" role="alert">
          {p.error}
        </div>
      </Show>
      <Show when={p.help && !p.error}>
        <div class="sp-field__help">{p.help}</div>
      </Show>
    </>
  );
  return (
    <Show
      when={p.inline}
      fallback={
        <div class={['sp-field', { 'sp-field--error': !!p.error }]} data-part="field" data-invalid={p.error ? '' : undefined}>
          {label()}
          {p.children}
          {notes()}
        </div>
      }
    >
      <div class={['sp-field sp-field--inline', { 'sp-field--error': !!p.error }]} data-part="field" data-inline="" data-invalid={p.error ? '' : undefined}>
        <div class="sp-field__control">{p.children}</div>
        <div class="sp-field__text">
          {label()}
          {notes()}
        </div>
      </div>
    </Show>
  );
});

/** Fields in runs: consecutive switches together, so a form can lay them out as a grid. */
export function fieldRuns<F extends { kind: string }>(fields: readonly F[]): { switches: boolean; fields: F[] }[] {
  const runs: { switches: boolean; fields: F[] }[] = [];
  for (const f of fields) {
    const sw = f.kind === 'boolean';
    const last = runs.at(-1);
    if (last && last.switches === sw) last.fields.push(f);
    else runs.push({ switches: sw, fields: [f] });
  }
  return runs;
}

/** The id of a Field's label, for controls that are named by it rather than by a `for` (groups of parts). */
export const labelIdOf = (controlId: string) => `${controlId}-label`;

const pad = (n: number) => String(n).padStart(2, '0');
const dayOf = (d: Date | undefined) => (d && !Number.isNaN(d.getTime()) ? `${d.getFullYear()}-${pad(d.getMonth() + 1)}-${pad(d.getDate())}` : null);
const timeOf = (d: Date | undefined) => (d && !Number.isNaN(d.getTime()) ? `${pad(d.getHours())}:${pad(d.getMinutes())}` : null);

/** The units a bytes field is typed in. */
const BYTE_UNITS = [
  ['MiB', 2 ** 20],
  ['GiB', 2 ** 30],
  ['TiB', 2 ** 40],
] as const;

/** The unit a size reads best in: the largest it is a whole number of, GiB for nothing yet. */
const unitOf = (v: number | undefined): number => {
  if (!v) return 1;
  for (let i = BYTE_UNITS.length - 1; i >= 0; i--) if (v % BYTE_UNITS[i]![1] === 0) return i;
  return 0;
};

/** 4294967296 → "4 GiB". */
export function bytesText(v: number): string {
  if (v < 2 ** 20) return `${v.toLocaleString()} B`;
  const i = Math.max(0, BYTE_UNITS.findLastIndex(([, m]) => v >= m));
  return `${+(v / BYTE_UNITS[i]![1]).toFixed(2)} ${BYTE_UNITS[i]![0]}`;
}

const choicesOf = (spec: FieldSpec): Choice[] => (spec.options ?? []).map((o) => ({ value: o.value, label: o.label }));

/** The field kinds, each drawn with one of the controls (controls.tsx). */
const CONTROLS = {
  text: (p: ControlProps<string>) => (
    <TextField
      id={p.id}
      value={p.value ?? ''}
      onChange={p.onChange}
      placeholder={p.spec.placeholder}
      mono={p.spec.mono}
      maxLength={p.spec.maxLength}
      suffix={p.spec.unit}
      readOnly={p.spec.readOnly}
      invalid={p.invalid}
    />
  ),
  secret: (p: ControlProps<string>) => (
    <PasswordInput
      id={p.id}
      value={p.value ?? ''}
      onChange={p.onChange}
      newPassword
      placeholder={p.spec.placeholder ?? (p.spec.stored ? 'Stored; type to replace' : '')}
      readOnly={p.spec.readOnly}
      invalid={p.invalid}
    />
  ),
  longtext: (p: ControlProps<string>) => (
    <TextArea id={p.id} value={p.value ?? ''} onChange={p.onChange} placeholder={p.spec.placeholder} maxLength={p.spec.maxLength} mono={p.spec.mono} readOnly={p.spec.readOnly} invalid={p.invalid} />
  ),
  number: (p: ControlProps<number | undefined>) => (
    <Show
      when={p.spec.slider}
      fallback={
        <NumberField
          id={p.id}
          value={p.value}
          onChange={p.onChange}
          min={p.spec.min}
          max={p.spec.max}
          step={p.spec.step}
          unit={p.spec.unit}
          placeholder={p.spec.placeholder}
          readOnly={p.spec.readOnly}
          invalid={p.invalid}
        />
      }
    >
      <Slider
        id={p.id}
        labelledBy={labelIdOf(p.id)}
        value={p.value}
        onChange={p.onChange}
        min={p.spec.min}
        max={p.spec.max}
        step={p.spec.step}
        unit={p.spec.unit}
        readOnly={p.spec.readOnly}
      />
    </Show>
  ),
  bytes: (p: ControlProps<number | undefined>) => {
    // The number is typed in the unit shown; switching the unit keeps the number and changes the size.
    const [unit, setUnit] = createSignal(untrack(() => unitOf(p.value)));
    const shown = () => (p.value === undefined ? undefined : +(p.value / BYTE_UNITS[unit()]![1]).toFixed(3));
    const set = (n: number | undefined, i = unit()) => p.onChange(n === undefined ? undefined : Math.round(n * BYTE_UNITS[i]![1]));
    return (
      <div class="sp-input-row">
        <NumberField id={p.id} value={shown()} onChange={(n) => set(n)} min={0} placeholder={p.spec.placeholder} readOnly={p.spec.readOnly} invalid={p.invalid} />
        <Segmented
          label="Unit"
          size="sm"
          value={BYTE_UNITS[unit()]![0]}
          options={BYTE_UNITS.map(([u]) => ({ value: u }))}
          readOnly={p.spec.readOnly}
          onChange={(u) => {
            const i = BYTE_UNITS.findIndex(([name]) => name === u);
            const n = shown();
            setUnit(i);
            if (n !== undefined) set(n, i);
          }}
        />
      </div>
    );
  },
  boolean: (p: ControlProps<boolean>) => <Switch id={p.id} checked={!!p.value} onChange={p.onChange} readOnly={p.spec.readOnly} />,
  enum: (p: ControlProps<string>) => (
    <Show
      when={p.spec.segmented}
      fallback={
        <Select
          labelledBy={labelIdOf(p.id)}
          value={p.value ?? ''}
          onChange={p.onChange}
          options={choicesOf(p.spec)}
          noneLabel={p.spec.required ? undefined : (p.spec.placeholder ?? 'None')}
          placeholder={p.spec.placeholder}
          readOnly={p.spec.readOnly}
          invalid={p.invalid}
        />
      }
    >
      <Segmented id={p.id} labelledBy={labelIdOf(p.id)} value={p.value} onChange={p.onChange} options={choicesOf(p.spec)} readOnly={p.spec.readOnly} />
    </Show>
  ),
  date: (p: ControlProps<string>) => (
    <DatePicker id={p.id} value={p.value || null} onChange={(v) => p.onChange(v ?? '')} placeholder={p.spec.placeholder} readOnly={p.spec.readOnly} invalid={p.invalid} />
  ),
  datetime: (p: ControlProps<Date | undefined>) => {
    // The time is kept while there is no day yet, so picking the day afterwards uses it.
    const [time, setTime] = createSignal<string | null>(untrack(() => timeOf(p.value)));
    const join = (day: string | null, t: string | null) => p.onChange(day ? new Date(`${day}T${t ?? '00:00'}`) : undefined);
    return (
      <div class="sp-input-row">
        <DatePicker id={p.id} value={dayOf(p.value)} onChange={(day) => join(day, time() ?? timeOf(p.value))} readOnly={p.spec.readOnly} invalid={p.invalid} />
        <TimeInput
          label="Time"
          value={timeOf(p.value) ?? time()}
          onChange={(t) => {
            setTime(t);
            if (dayOf(p.value)) join(dayOf(p.value), t);
          }}
          readOnly={p.spec.readOnly}
          invalid={p.invalid}
        />
      </div>
    );
  },
  tags: (p: ControlProps<string[]>) => (
    <TagInput
      id={p.id}
      value={p.value ?? []}
      onChange={p.onChange}
      suggestions={p.spec.options?.map((o) => o.value)}
      placeholder={p.spec.placeholder}
      readOnly={p.spec.readOnly}
      invalid={p.invalid}
    />
  ),
  json: (p: ControlProps<unknown>) => {
    const [draft, setDraft] = createSignal<string | undefined>(undefined);
    const shown = () => draft() ?? (p.value instanceof JsonText ? p.value.text : p.value === undefined ? '' : json(p.value, 2));
    return (
      <TextArea
        id={p.id}
        value={shown()}
        rows={5}
        mono
        readOnly={p.spec.readOnly}
        invalid={p.invalid}
        onChange={(raw) => {
          setDraft(raw);
          if (raw.trim() === '') return p.onChange(undefined);
          try {
            p.onChange(JSON.parse(raw));
          } catch (e) {
            p.onChange(new JsonText(raw, `Not valid JSON: ${e instanceof Error ? e.message : String(e)}`));
          }
        }}
      />
    );
  },
} satisfies Record<(typeof FIELD_KINDS)[number], Component<any>>;

/** The controls as parts, by kind. */
export const Controls: Record<string, Component<ControlProps>> = Object.fromEntries(
  FIELD_KINDS.map((k) => [k, def(`sparrow.field.${k}@1` as keyof KitParts, CONTROLS[k] as Component<any>)]),
);

/** The control for a spec's kind; a kind no part is registered for draws as json, or text for a string. */
export function Control(p: ControlProps): JSX.Element {
  const part = createMemo(() => {
    const name = `sparrow.field.${p.spec.kind}@1`;
    if (PART_NAME.test(name) && root.parts.has(name)) return root.parts.component<ControlProps>(name);
    return typeof p.value === 'string' ? Controls.text! : Controls.json!;
  });
  return <Dynamic component={part()} {...p} />;
}

export const Form = def('sparrow.form@1', (p) => {
  // Cells, not signals: two changes in one tick (a control setting two fields) must both land.
  const values = cell<Record<string, unknown>>(untrack(() => ({ ...(p.value ?? {}) })));
  const value = () => values.get();
  const shownCell = cell<Record<string, string>>({});
  const shown = () => shownCell.get();
  const [error, setError] = createSignal<string>('');
  const [busy, setBusy] = createSignal(false);
  const base = createUniqueId();
  const problems = () => ({ ...(p.problems ?? {}), ...shown() });
  const change = (key: string, v: unknown) => {
    const next = { ...values.peek(), [key]: v };
    values.set(next);
    const { [key]: gone, ...rest } = shownCell.peek();
    if (gone) shownCell.set(rest);
    p.onChange?.(next);
  };
  const submit = async (ev: SubmitEvent) => {
    ev.preventDefault();
    if (busy()) return;
    const v = values.peek();
    const found = validate(p.fields, v);
    shownCell.set(found);
    if (Object.keys(found).length > 0) return;
    setError('');
    setBusy(true);
    try {
      await p.onSubmit(v);
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  };
  return (
    <form class="sp-form" data-part="form" data-busy={busy() ? '' : undefined} novalidate onSubmit={(ev) => void submit(ev)}>
      <For each={fieldRuns(p.fields)}>
        {(run) => {
          const fields = () => (
            <For each={run.fields}>
              {(f: FieldSpec) => (
                <Field inline={run.switches} label={titleOf(f)} help={f.help} error={problems()[f.key]} required={f.required} for={`${base}-${f.key}`}>
                  <Control id={`${base}-${f.key}`} spec={f} value={value()[f.key]} invalid={!!problems()[f.key]} onChange={(v) => change(f.key, v)} />
                </Field>
              )}
            </For>
          );
          return run.switches ? <div class="sp-switches">{fields()}</div> : fields();
        }}
      </For>
      <Show when={error()}>
        <Callout tone="danger">{error()}</Callout>
      </Show>
      <div class="sp-form__actions">
        <Button type="submit" variant="primary" busy={busy()}>
          {p.submit ?? 'Save'}
        </Button>
      </div>
    </form>
  );
});

// ---------------------------------------------------------------------------------------------------------------
// Dialogs and toasts
// ---------------------------------------------------------------------------------------------------------------

export const Dialog = def('sparrow.dialog@1', (p) => (
  <DialogRoot open={p.open} presentation={sheetOr('dialog')} onOpenChange={(next: boolean) => { if (!next) p.onClose(); }}>
    <DialogBackdrop class="sp-ui sp-scrim sp-scrim--center" />
    <DialogContent class={['sp-ui sp-dialog', `sp-dialog--${p.size ?? 'md'}`]} data-part="dialog" data-size={p.size ?? 'md'}>
      <div class="sp-dialog__head">
        <div class="sp-dialog__titles">
          <DialogTitle class="sp-dialog__title">{p.title}</DialogTitle>
          <Show when={p.description}>
            <DialogDescription class="sp-dialog__sub">{p.description}</DialogDescription>
          </Show>
        </div>
        <IconButton icon="x" label="Close" onClick={() => p.onClose()} />
      </div>
      <Show when={p.children}>
        <div class="sp-dialog__body">{p.children}</div>
      </Show>
      <Show when={p.footer}>
        <div class="sp-dialog__foot">{p.footer}</div>
      </Show>
    </DialogContent>
  </DialogRoot>
));

// A flow owns the window while it is open, as the sign-in does. Esc leaves it, unless something inside it (a select's
// list, say) took the key first.
function FlowFrame(p: FlowProps): JSX.Element {
  const at = createMemo(() => (p.steps ?? []).findIndex((s) => s.id === p.step));
  const titleId = createUniqueId();
  return (
    <div
      class="sp-ui sp-immersive sp-flow"
      data-part="flow"
      data-size={p.size ?? 'md'}
      role="dialog"
      aria-modal="true"
      aria-labelledby={titleId}
      tabindex="-1"
      ref={(el: HTMLElement) => queueMicrotask(() => { if (!el.contains(document.activeElement)) el.focus(); })}
      onKeyDown={(ev: KeyboardEvent) => {
        if (ev.key !== 'Escape' || ev.defaultPrevented) return;
        ev.preventDefault();
        p.onClose();
      }}
    >
      <div class="sp-flow__bar">
        <div class="sp-flow__start" />
        <div class="sp-flow__name" id={titleId}>
          {p.title}
        </div>
        <div class="sp-flow__end">
          <Button variant="ghost" onClick={() => p.onClose()}>
            {p.closeLabel ?? 'Cancel'}
          </Button>
        </div>
      </div>
      <Show when={p.steps?.length}>
        <ol class="sp-flow__steps" aria-label="Steps">
          <For each={p.steps}>
            {(s, i) => (
              <li
                class={['sp-flow__step', i() < at() && 'sp-flow__step--done', i() === at() && 'sp-flow__step--here']}
                aria-current={i() === at() ? 'step' : undefined}
              >
                <span class="sp-flow__num">{i() < at() ? <Icon name="check" size="sm" /> : i() + 1}</span>
                <span class="sp-flow__label">{s.label}</span>
              </li>
            )}
          </For>
        </ol>
      </Show>
      <div class={['sp-flow__stage', p.size === 'full' && 'sp-flow__stage--full']}>
        <div class={['sp-flow__card', `sp-flow__card--${p.size ?? 'md'}`]}>
          <Show when={p.heading}>
            <h1 class="sp-flow__heading">{p.heading}</h1>
          </Show>
          <Show when={p.description}>
            <p class="sp-flow__text">{p.description}</p>
          </Show>
          {p.children}
          <Show when={p.footer || p.onBack}>
            <div class="sp-flow__foot">
              <div class="sp-flow__foot-inner">
                <Show when={p.onBack}>
                  <span class="sp-flow__back">
                    <Button icon="back" onClick={() => p.onBack?.()}>
                      Back
                    </Button>
                  </span>
                </Show>
                {p.footer}
              </div>
            </div>
          </Show>
        </div>
      </div>
    </div>
  );
}

export const Flow = def('sparrow.flow@1', (p) => (
  <Show when={p.open}>
    <Portal>
      <FlowFrame {...p} />
    </Portal>
  </Show>
));

// An alert dialog waits for an answer: a click outside doesn't close it, and Escape or Cancel answers no.
export const Confirm = def('sparrow.confirm@1', (p) => (
  <AlertDialog open onOpenChange={(open: boolean, d: { returnValue?: string }) => { if (!open) p.onResult(d.returnValue === 'confirm'); }}>
    <AlertDialogBackdrop class="sp-ui sp-scrim sp-scrim--center" />
    <AlertDialogContent class="sp-ui sp-dialog sp-dialog--sm" data-part="confirm" data-size="sm">
      <div class="sp-dialog__head">
        <div class="sp-dialog__titles">
          <AlertDialogTitle class="sp-dialog__title">{p.title}</AlertDialogTitle>
        </div>
      </div>
      <Show when={p.body}>
        <div class="sp-dialog__body">
          <AlertDialogDescription class="sp-muted">{p.body}</AlertDialogDescription>
        </div>
      </Show>
      <div class="sp-dialog__foot">
        <AlertDialogClose class="sp-btn" value="cancel">Cancel</AlertDialogClose>
        <AlertDialogClose class={['sp-btn', p.danger ? 'sp-btn--danger' : 'sp-btn--primary']} value="confirm">
          {p.confirm ?? 'OK'}
        </AlertDialogClose>
      </div>
    </AlertDialogContent>
  </AlertDialog>
));

export const Prompt = def('sparrow.prompt@1', (p) => {
  let answered = false;
  const answer = (v: unknown) => {
    if (answered) return;
    answered = true;
    p.onResult(v);
  };
  return (
    <AlertDialog open onOpenChange={(open: boolean) => { if (!open) answer(undefined); }}>
      <AlertDialogBackdrop class="sp-ui sp-scrim sp-scrim--center" />
      <AlertDialogContent class="sp-ui sp-dialog sp-dialog--sm" data-part="prompt" data-size="sm">
        <div class="sp-dialog__head">
          <div class="sp-dialog__titles">
            <AlertDialogTitle class="sp-dialog__title">{p.title}</AlertDialogTitle>
            <Show when={p.body}>
              <AlertDialogDescription class="sp-dialog__sub">{p.body}</AlertDialogDescription>
            </Show>
          </div>
          <AlertDialogClose class="sp-icon-btn" aria-label="Cancel">
            <Icon name="x" />
          </AlertDialogClose>
        </div>
        <div class="sp-dialog__body">
          <Form
            fields={[{ ...p.field, required: p.field.required ?? true }]}
            value={{ [p.field.key]: untrack(() => p.value) }}
            submit={p.confirm ?? 'OK'}
            onSubmit={(v) => answer(v[p.field.key])}
          />
        </div>
      </AlertDialogContent>
    </AlertDialog>
  );
});

const TOAST_TYPE: Record<Tone, ToastType> = { neutral: 'default', info: 'info', ok: 'success', warn: 'warning', danger: 'error' };

/** How long a toast shows: 5 s, at least 8 s with an action, and 0 for until it's dismissed. */
export const toastDuration = (t: ToastOptions): number => (t.duration === 0 ? Infinity : Math.max(t.duration ?? 5000, t.action ? 8000 : 0));

// ui-sdk's toaster times, stacks, pauses and announces the toasts; `items` is the queue, and a toast that leaves it
// (timed out, closed, swiped, or dismissed by code) leaves both.
export const Toasts = def('sparrow.toasts@1', (p) => {
  const toaster = createToaster<JSX.Element>();
  const shown = new Set<number>();
  createEffect(
    () => [...p.items],
    (items: readonly Toast[]) => {
      const live = new Set(items.map((t) => t.id));
      for (const id of [...shown]) {
        if (live.has(id)) continue;
        shown.delete(id);
        toaster.dismiss(String(id));
      }
      for (const t of items) {
        if (shown.has(t.id)) continue;
        shown.add(t.id);
        toaster({
          id: String(t.id),
          title: t.title,
          description: t.description,
          type: TOAST_TYPE[t.tone ?? 'neutral'],
          duration: toastDuration(t),
          data: t.tone ?? 'neutral',
          action: t.action && { label: t.action.label, onAction: () => t.action!.run() },
          onDismiss: () => {
            if (!shown.delete(t.id)) return;
            p.dismiss(t.id);
          },
        });
      }
    },
  );
  onCleanup(() => toaster.dismiss());
  return (
    <ToastRegion toaster={toaster} class="sp-ui sp-toasts" data-part="toasts" aria-label="Notifications" side="bottom" align="end">
      {(t: ToastData<JSX.Element>) => (
        <ToastPart class="sp-toast" data-part="toast" data-tone={t.data as Tone}>
          <span class={['sp-dot', DOT[t.data as Tone]]} />
          <div class="sp-toast__text">
            <ToastTitle class="sp-toast__title" />
            <Show when={t.description}>
              <ToastDescription class="sp-toast__desc" />
            </Show>
          </div>
          <Show when={t.action}>
            <ToastAction class="sp-btn sp-btn--sm" />
          </Show>
          <ToastClose class="sp-icon-btn sp-icon-btn--sm" aria-label="Dismiss">
            <Icon name="x" size="sm" />
          </ToastClose>
        </ToastPart>
      )}
    </ToastRegion>
  );
});

/** Draws the queued toasts and the open confirm and prompt dialogs. Mount it once, where the shell draws. */
export function Outlet(): JSX.Element {
  const o = root.overlays;
  return (
    <>
      <Toasts items={o.toasts.get()} dismiss={(id) => o.dismiss(id)} />
      <For each={o.modals.get()}>
        {(m) =>
          m.kind === 'confirm' ? (
            <Confirm {...(m.options as KitParts['sparrow.confirm@1'])} onResult={(ok) => m.resolve(ok)} />
          ) : (
            <Prompt {...(m.options as KitParts['sparrow.prompt@1'])} onResult={(v) => m.resolve(v)} />
          )
        }
      </For>
    </>
  );
}
