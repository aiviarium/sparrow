/// <reference lib="dom" />
// Data (spec/ui.md section 3): the table, lists of rows, property lists, the filter and selection bars and the tree.
// The table is the one table of the kit: sorting, selection, reordering, a head with search and filters, group
// rows, a row menu, virtual rows for long tables, and a list layout on a phone.

import { For, Show, createMemo, createSignal } from 'solid-js';
import type { JSX } from '@solidjs/web';
import { Toolbar, ToolbarButton } from '@ui-sdk/solid/toolbar';
import { Tree as TreeRoot, TreeGroup, TreeItem, TreeItemIndicator, TreeItemLabel } from '@ui-sdk/solid/tree';
import { cell } from './cell.js';
import { Checkbox, SearchField } from './controls.js';
import { def } from './def.js';
import { Button, DOT, Icon, IconButton, Menu, Value, textOf } from './kit.js';
import type { MenuItem } from './nav.js';
import { ordered, PointMenu, Popover } from './overlays.js';
import { phone } from './phone.js';
import { Avatar, Count } from './primitives.js';
import { root } from './root.js';
import type { Column, Sort, TreeNode } from './types.js';
import { windowed } from './virtual.js';

// ---------- helpers ----------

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

/** The runs of rows with the same group, in their order. */
export function groupRuns<R>(rows: readonly R[], group?: (row: R) => string): { group: string; rows: R[] }[] {
  const out: { group: string; rows: R[] }[] = [];
  for (const r of rows) {
    const g = group?.(r) ?? '';
    const last = out[out.length - 1];
    if (last && last.group === g) last.rows.push(r);
    else out.push({ group: g, rows: [r] });
  }
  return out;
}

/** Puts text on the clipboard and says so in a toast; when the browser won't, the toast shows the text. */
export async function copyText(text: string, what = 'Copied'): Promise<void> {
  try {
    await navigator.clipboard.writeText(text);
    root.overlays.toast({ title: what, tone: 'ok', duration: 2000 });
  } catch {
    root.overlays.toast({ title: 'Copy it by hand', description: text, tone: 'warn' });
  }
}

/** A table past this many rows draws only those in view, unless told otherwise. */
export const VIRTUAL_FROM = 200;

type Item<R> = { group: string; row?: undefined } | { group?: undefined; row: R };

type MenuAt = { x: number; y: number; items: MenuItem[]; back?: HTMLElement | null };

// ---------- table ----------

export const Table = def('sparrow.table@1', (p) => {
  const ownSort = cell<Sort | undefined>(undefined);
  const sort = () => p.sort ?? ownSort.get();
  const cellOf = (col: Column<any>, row: any): unknown => (col.value ? col.value(row) : row?.[col.key]);
  const rows = createMemo(() => {
    const s = sort();
    if (!s || p.onSort) return p.rows;
    const col = p.columns.find((c) => c.key === s.key);
    if (!col) return p.rows;
    const out = [...p.rows].sort((a, b) => compare(cellOf(col, a), cellOf(col, b)));
    return s.dir === 'desc' ? out.reverse() : out;
  });
  const items = createMemo<Item<any>[]>(() => {
    if (!p.group) return rows().map((row) => ({ row }));
    const out: Item<any>[] = [];
    for (const run of groupRuns(rows(), p.group)) {
      if (run.group) out.push({ group: run.group });
      for (const row of run.rows) out.push({ row });
    }
    return out;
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
  // Reordering: a handle per row while no sort or group is active. The drop target is read in the drop handler, so
  // it lives in a cell (reads are immediate) rather than a signal.
  const reorderable = () => !!p.onReorder && !sort() && !p.group;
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
    moveTo(key, ks[j]!, ev.key === 'ArrowDown');
    // The row's node moves, which can drop focus; put it back on the handle once it has.
    setTimeout(() => body?.querySelector<HTMLElement>(`tr[data-key="${CSS.escape(key)}"] .sp-table__grip`)?.focus(), 0);
  };

  // The row menu also opens on a right-click, a long press or Shift+F10 on the row.
  const [menuAt, setMenuAt] = createSignal<MenuAt>();
  const openMenuAt = (row: any, x: number, y: number, back: HTMLElement | null) => {
    const list = p.menu?.(row) ?? [];
    if (list.length) setMenuAt({ x, y, items: list, back });
  };

  const virtual = () => p.virtual ?? p.rows.length > VIRTUAL_FROM;
  const win = windowed(() => items().length, { on: virtual });
  const shown = createMemo(() => {
    const r = win.range();
    return items().slice(r.start, r.end);
  });
  const span = () => p.columns.length + (reorderable() ? 1 : 0) + (p.onSelect ? 1 : 0) + (p.menu ? 1 : 0);
  const asList = () => phone() && p.phone !== 'table';
  const chrome = () => !!(p.search || p.tools || p.note);

  const cellContent = (col: Column<any>, row: any): JSX.Element => (
    <Show when={col.render} fallback={<Show when={col.spec} fallback={textOf(cellOf(col, row))}>{(spec) => <Value spec={spec()} value={cellOf(col, row)} />}</Show>}>
      {(render) => <>{render()(row)}</>}
    </Show>
  );

  const head = () => (
    <thead hidden={p.head === false}>
      <tr>
        <Show when={reorderable()}>
          <th class="sp-table__drag" aria-label="Order" />
        </Show>
        <Show when={p.onSelect}>
          <th class="sp-table__check">
            <Checkbox ariaLabel="Select all" checked={allOn() ? true : selected().size ? 'mixed' : false} onChange={() => p.onSelect?.(allOn() ? [] : p.rows.map((r) => p.key(r)))} />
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
  );

  const rowEl = (row: () => any): JSX.Element => {
    const key = () => p.key(row());
    return (
      <tr
        data-key={key()}
        data-selected={selected().has(key()) ? '' : undefined}
        data-dim={p.dim?.(row()) ? '' : undefined}
        data-dragging={dragging.get() === key() ? '' : undefined}
        class={{
          'sp-table__row--open': !!p.onOpen,
          'sp-table__row--selected': selected().has(key()),
          'sp-table__row--dragging': dragging.get() === key(),
          'sp-table__row--drop-before': dropAt.get()?.key === key() && !dropAt.get()!.after,
          'sp-table__row--drop-after': dropAt.get()?.key === key() && dropAt.get()!.after,
        }}
        onClick={() => p.onOpen?.(row())}
        onContextMenu={(ev) => {
          if (!p.menu || (ev.target as Element).closest('input, textarea, [contenteditable]')) return;
          ev.preventDefault();
          openMenuAt(row(), ev.clientX, ev.clientY, ev.currentTarget.querySelector<HTMLElement>('.sp-actions button'));
        }}
        onKeyDown={(ev) => {
          if (!p.menu || !(ev.key === 'ContextMenu' || (ev.shiftKey && ev.key === 'F10'))) return;
          ev.preventDefault();
          const box = (ev.target as HTMLElement).getBoundingClientRect();
          openMenuAt(row(), box.left + 12, box.bottom - 4, ev.target as HTMLElement);
        }}
        onDragOver={(ev) => {
          const from = dragging.peek();
          if (!from) return;
          ev.preventDefault();
          const box = ev.currentTarget.getBoundingClientRect();
          const at = { key: key(), after: ev.clientY > box.top + box.height / 2 };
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
              onKeyDown={(ev) => onHandleKey(ev, key())}
              onDragStart={(ev) => {
                dragging.set(key());
                if (ev.dataTransfer) {
                  ev.dataTransfer.effectAllowed = 'move';
                  ev.dataTransfer.setData('text/plain', key());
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
            <Checkbox ariaLabel="Select row" checked={selected().has(key())} onChange={() => toggle(key())} />
          </td>
        </Show>
        <For each={p.columns}>{(col) => <td class={{ 'sp-table__end': col.align === 'end' }}>{cellContent(col, row())}</td>}</For>
        <Show when={p.menu}>
          {(menu) => (
            <td class="sp-actions" onClick={(ev) => ev.stopPropagation()}>
              <Menu items={menu()(row())} label="Row actions" />
            </td>
          )}
        </Show>
      </tr>
    );
  };

  const table = () => (
    <table class="sp-table" data-part="table" data-virtual={virtual() ? '' : undefined} aria-label={chrome() ? undefined : p.label}>
      {head()}
      <tbody ref={body}>
        <Show when={win.range().before > 0}>
          <tr class="sp-table__spacer" aria-hidden="true">
            <td colspan={span()} style={{ height: `${win.range().before}px` }} />
          </tr>
        </Show>
        <For each={shown()} keyed={(it: Item<any>) => (it.row !== undefined ? `r:${p.key(it.row)}` : `g:${it.group}`)}>
          {(it) => (
            <Show when={it().row !== undefined} fallback={<tr class="sp-table__group"><th colspan={span()} scope="colgroup">{it().group}</th></tr>}>
              {rowEl(() => it().row)}
            </Show>
          )}
        </For>
        <Show when={win.range().after > 0}>
          <tr class="sp-table__spacer" aria-hidden="true">
            <td colspan={span()} style={{ height: `${win.range().after}px` }} />
          </tr>
        </Show>
      </tbody>
    </table>
  );

  // On a phone: the first column is the row's title, the others are under it, and an end-aligned last column sits
  // at the row's end.
  const list = () => {
    const first = () => p.columns[0];
    const last = () => (p.columns.length > 1 && p.columns[p.columns.length - 1]!.align === 'end' ? p.columns[p.columns.length - 1] : undefined);
    const rest = () => p.columns.slice(1).filter((c) => c !== last());
    return (
      <div class="sp-list sp-table-list" data-part="table" data-layout="list" role="list" aria-label={chrome() ? undefined : p.label}>
        <Show when={win.range().before > 0}>
          <div class="sp-list__spacer" aria-hidden="true" style={{ height: `${win.range().before}px` }} />
        </Show>
        <For each={shown()} keyed={(it: Item<any>) => (it.row !== undefined ? `r:${p.key(it.row)}` : `g:${it.group}`)}>
          {(it) => (
            <Show when={it().row !== undefined} fallback={<div class="sp-list__group" role="presentation">{it().group}</div>}>
              <div
                class={['sp-list__row', { 'sp-list__row--open': !!p.onOpen }]}
                role="listitem"
                data-key={p.key(it().row)}
                data-selected={selected().has(p.key(it().row)) ? '' : undefined}
                data-dim={p.dim?.(it().row) ? '' : undefined}
                onClick={() => p.onOpen?.(it().row)}
              >
                <Show when={p.onSelect}>
                  <span class="sp-list__check" onClick={(ev) => ev.stopPropagation()}>
                    <Checkbox ariaLabel="Select row" checked={selected().has(p.key(it().row))} onChange={() => toggle(p.key(it().row))} />
                  </span>
                </Show>
                <div class="sp-list__text">
                  <div class="sp-list__name">{first() ? cellContent(first()!, it().row) : null}</div>
                  <Show when={rest().length}>
                    <div class="sp-list__sub sp-table-list__sub">
                      <For each={rest()}>{(c) => <span class="sp-table-list__cell" data-key={c.key}>{cellContent(c, it().row)}</span>}</For>
                    </div>
                  </Show>
                </div>
                <Show when={last() || p.menu}>
                  <div class="sp-list__actions" onClick={(ev) => ev.stopPropagation()}>
                    <Show when={last()}>{(c) => cellContent(c(), it().row)}</Show>
                    <Show when={p.menu}>{(menu) => <Menu items={menu()(it().row)} label="Row actions" />}</Show>
                  </div>
                </Show>
              </div>
            </Show>
          )}
        </For>
        <Show when={win.range().after > 0}>
          <div class="sp-list__spacer" aria-hidden="true" style={{ height: `${win.range().after}px` }} />
        </Show>
      </div>
    );
  };

  const body_ = () => (
    <Show when={p.rows.length > 0} fallback={<Show when={chrome()} fallback={p.empty}><div class="sp-table-box__empty">{p.empty}</div></Show>}>
      <Show when={virtual()} fallback={asList() ? list() : table()}>
        <div
          class="sp-table-scroll"
          data-layout={asList() ? 'list' : undefined}
          style={{ height: p.height ?? '480px' }}
          ref={(el: HTMLElement) => {
            win.attach(el);
            queueMicrotask(() => win.measure(el.querySelector('tbody tr:not(.sp-table__spacer), .sp-list__row') ?? undefined));
          }}
          onScroll={() => win.onScroll()}
        >
          {asList() ? list() : table()}
        </div>
      </Show>
    </Show>
  );

  return (
    <>
      <Show when={chrome()} fallback={body_()}>
        <section class="sp-table-box" data-part="data-table" aria-label={p.label}>
          <div class="sp-table-box__head">
            <Show when={p.search}>
              {(s) => <SearchField value={s().value} onChange={s().onChange} label={s().placeholder ?? 'Search'} placeholder={s().placeholder} />}
            </Show>
            <Show when={p.tools}>
              <div class="sp-table-box__tools">{p.tools}</div>
            </Show>
          </div>
          <Show when={p.note}>
            <div class="sp-table-box__note">{p.note}</div>
          </Show>
          {body_()}
        </section>
      </Show>
      <PointMenu at={menuAt()} onClose={() => setMenuAt(undefined)} label="Row actions" />
    </>
  );
});

/** The kit's table under the name other kits give it. */
export const DataTable = Table;

// ---------- lists of rows ----------

export const ListRow = def('sparrow.list-row@1', (p) => {
  const name = () => (typeof p.label === 'string' ? p.label : p.id);
  return (
    <div
      class={['sp-list__row', { 'sp-list__row--open': !!p.onOpen && !p.disabled }]}
      data-part="list-row"
      role="listitem"
      data-selected={p.selected ? '' : undefined}
      data-disabled={p.disabled ? '' : undefined}
      onClick={() => !p.disabled && p.onOpen?.()}
    >
      <Show when={p.selectable}>
        <span class="sp-list__check" onClick={(ev) => ev.stopPropagation()}>
          <Checkbox ariaLabel={`Select ${name()}`} checked={!!p.selected} disabled={p.disabled} onChange={(on) => p.onSelectChange?.(!!on)} />
        </span>
      </Show>
      <Show when={p.avatar} fallback={<Show when={p.icon}>{(n) => <Icon name={n()} />}</Show>}>
        {(a) => <Avatar name={a().name} src={a().src} size="sm" decorative />}
      </Show>
      <Show when={p.tone}>{(t) => <span class={['sp-dot', DOT[t()]]} />}</Show>
      <div class="sp-list__text">
        <Show when={p.onOpen && !p.disabled} fallback={<div class="sp-list__name">{p.label}</div>}>
          <button
            type="button"
            class="sp-list__name sp-list__open"
            onClick={(ev) => {
              ev.stopPropagation();
              p.onOpen?.();
            }}
          >
            {p.label}
          </button>
        </Show>
        <Show when={p.sub}>
          <div class="sp-list__sub">{p.sub}</div>
        </Show>
      </div>
      <Show when={p.end || p.menu?.length}>
        <div class="sp-list__actions" onClick={(ev) => ev.stopPropagation()}>
          {p.end}
          <Show when={p.menu?.length}>
            <Menu items={p.menu!} label={`Actions for ${name()}`} />
          </Show>
        </div>
      </Show>
    </div>
  );
});

export const Rows = def('sparrow.rows@1', (p) => {
  const selected = createMemo(() => new Set(p.selected ?? []));
  const set = (id: string, on: boolean) => {
    const next = new Set(selected());
    if (on) next.add(id);
    else next.delete(id);
    p.onSelect?.([...next]);
  };
  return (
    <Show when={p.items.length > 0} fallback={p.empty}>
      <div class="sp-list" data-part="rows" role="list" aria-label={p.label}>
        <For each={groupRuns(p.items, (r) => r.group ?? '')}>
          {(run) => (
            <>
              <Show when={run.group}>
                <div class="sp-list__group" role="presentation">
                  {run.group}
                </div>
              </Show>
              <For each={run.rows}>
                {(item) => <ListRow {...item} selectable={!!p.onSelect} selected={selected().has(item.id)} onSelectChange={(on) => set(item.id, on)} />}
              </For>
            </>
          )}
        </For>
      </div>
    </Show>
  );
});

/** The kit's rows under the name other kits give them. */
export const RowList = Rows;

// ---------- property list ----------

export const Props = def('sparrow.props@1', (p) => (
  <dl class={['sp-props', { 'sp-props--stacked': !!p.stacked }]} data-part="props" aria-label={p.label}>
    <For each={p.items}>
      {(item) => (
        <div class="sp-props__item">
          <dt>{item.label}</dt>
          <dd class={{ 'sp-props__plain': !item.mono }}>
            <span class="sp-props__value">{item.value}</span>
            <Show when={item.copy !== undefined}>
              <IconButton icon="copy" size="sm" label={`Copy ${typeof item.label === 'string' ? item.label : ''}`.trim()} onClick={() => void copyText(item.copy!)} />
            </Show>
            <Show when={item.help}>
              <span class="sp-props__help">{item.help}</span>
            </Show>
          </dd>
        </div>
      )}
    </For>
  </dl>
));

/** The kit's property list under the name other kits give it. */
export const PropertyList = Props;

// ---------- filter bar ----------

export const FilterBar = def('sparrow.filter-bar@1', (p) => {
  const chosen = (key: string) => p.value[key] ?? [];
  const set = (key: string, values: string[]) => p.onChange({ ...p.value, [key]: values });
  const flip = (f: { key: string; single?: boolean }, v: string) => {
    const cur = chosen(f.key);
    if (f.single) set(f.key, cur[0] === v ? [] : [v]);
    else set(f.key, cur.includes(v) ? cur.filter((x) => x !== v) : [...cur, v]);
  };
  const labelOf = (f: (typeof p.filters)[number], v: string) => f.options.find((o) => o.value === v)?.label ?? v;
  const active = () => p.filters.filter((f) => chosen(f.key).length > 0);
  return (
    <div class="sp-filter-bar" data-part="filter-bar">
      <div class="sp-filter-bar__row">
        <Show when={p.search}>{(s) => <SearchField value={s().value} onChange={s().onChange} label={s().placeholder ?? 'Search'} placeholder={s().placeholder} />}</Show>
        <For each={p.filters}>
          {(f) => (
            <Popover
              title={f.label}
              trigger={(t) => (
                <button {...t} type="button" class="sp-btn sp-btn--sm sp-filter-bar__pick" data-on={chosen(f.key).length ? '' : undefined}>
                  <Icon name="filter" size="sm" />
                  {f.label}
                  <Show when={chosen(f.key).length}>
                    <Count value={chosen(f.key).length} />
                  </Show>
                </button>
              )}
            >
              <div class="sp-filter-bar__options" role="group" aria-label={f.label}>
                <For each={f.options}>
                  {(o) => <Checkbox label={o.label ?? o.value} checked={chosen(f.key).includes(o.value)} disabled={o.disabled} onChange={() => flip(f, o.value)} />}
                </For>
              </div>
            </Popover>
          )}
        </For>
        <Show when={p.end}>
          <div class="sp-filter-bar__end">{p.end}</div>
        </Show>
      </div>
      <Show when={active().length}>
        <div class="sp-filter-bar__chips" aria-label="Filters on">
          <For each={active()}>
            {(f) => (
              <For each={chosen(f.key)}>
                {(v) => (
                  <span class="sp-chip sp-filter-bar__chip">
                    <span class="sp-filter-bar__key">{f.label}:</span> {labelOf(f, v)}
                    <button type="button" class="sp-chip__remove" aria-label={`Remove ${f.label}: ${labelOf(f, v)}`} onClick={() => flip(f, v)}>
                      <Icon name="x" size="sm" />
                    </button>
                  </span>
                )}
              </For>
            )}
          </For>
          <Button size="sm" variant="ghost" onClick={() => p.onChange({})}>
            Clear all
          </Button>
        </div>
      </Show>
    </div>
  );
});

// ---------- selection bar ----------

export const SelectionBar = def('sparrow.selection-bar@1', (p) => (
  <Show when={p.count > 0}>
    <div class="sp-selection-bar" data-part="selection-bar">
      <Toolbar class="sp-selection-bar__inner" aria-label="Selection">
        <span class="sp-selection-bar__count" aria-live="polite">
          {p.count} {p.noun ? `${p.noun(p.count)} selected` : 'selected'}
        </span>
        <For each={ordered(p.actions)}>
          {(a) => (
            <ToolbarButton
              class={['sp-btn sp-btn--sm', { 'sp-btn--danger': !!a.danger }]}
              disabled={a.disabled}
              onClick={() => a.run()}
            >
              <Show when={a.icon}>{(n) => <Icon name={n()} size="sm" />}</Show>
              {a.label}
            </ToolbarButton>
          )}
        </For>
        <ToolbarButton class="sp-icon-btn sp-icon-btn--sm sp-selection-bar__clear" aria-label="Clear the selection" onClick={() => p.onClear()}>
          <Icon name="x" size="sm" />
        </ToolbarButton>
      </Toolbar>
    </div>
  </Show>
));

// ---------- tree ----------

export const Tree = def('sparrow.tree@1', (p) => {
  const [menuAt, setMenuAt] = createSignal<MenuAt>();
  const byId = createMemo(() => {
    const m = new Map<string, TreeNode>();
    const walk = (ns: TreeNode[]) => ns.forEach((n) => (m.set(n.id, n), n.children && walk(n.children)));
    walk(p.items);
    return m;
  });
  const openMenu = (ev: { clientX: number; clientY: number }, el: HTMLElement) => {
    const id = el.closest<HTMLElement>('[data-slot="tree-item"]')?.dataset.value;
    const node = id ? byId().get(id) : undefined;
    const items = node && p.menu ? p.menu(node) : [];
    if (items.length) setMenuAt({ x: ev.clientX, y: ev.clientY, items, back: el.closest<HTMLElement>('[data-slot="tree-item"]') });
  };
  function Nodes(q: { nodes: TreeNode[] }): JSX.Element {
    return (
      <For each={q.nodes}>
        {(n) => (
          <TreeItem class="sp-tree__item" value={n.id} label={n.label} disabled={n.disabled} branch={n.children !== undefined} data-value={n.id}>
            <TreeItemLabel class="sp-tree__row">
              <Show when={n.children !== undefined} fallback={<span class="sp-tree__spacer" />}>
                <TreeItemIndicator class="sp-tree__indicator">
                  <Icon name="chevron-right" size="sm" />
                </TreeItemIndicator>
              </Show>
              <Show when={n.icon}>{(i) => <Icon name={i()} size="sm" />}</Show>
              <Show when={n.tone}>{(t) => <span class={['sp-dot', DOT[t()]]} />}</Show>
              <span class="sp-tree__label">{n.label}</span>
              <Show when={n.meta}>
                <span class="sp-tree__meta">{n.meta}</span>
              </Show>
            </TreeItemLabel>
            <Show when={n.children?.length}>
              <TreeGroup class="sp-tree__group">
                <Nodes nodes={n.children!} />
              </TreeGroup>
            </Show>
          </TreeItem>
        )}
      </For>
    );
  }
  const data = createMemo(() => {
    const conv = (ns: TreeNode[]): { value: string; label: string; disabled?: boolean; children?: unknown[] }[] =>
      ns.map((n) => ({ value: n.id, label: n.label, disabled: n.disabled, children: n.children && conv(n.children) }));
    return conv(p.items);
  });
  return (
    <>
      <TreeRoot
        class="sp-tree"
        data-part="tree"
        aria-label={p.label}
        items={data() as never}
        value={p.selected === undefined ? undefined : p.selected}
        onValueChange={(v: string | null) => p.onSelect?.(v)}
        expanded={p.expanded}
        onExpandedChange={(ids: string[]) => p.onExpandedChange?.(ids)}
        current={p.current}
        onAction={p.onOpen ? (id: string) => p.onOpen!(id) : undefined}
        loadChildren={p.onLoad ? (id: string) => p.onLoad!(id) : undefined}
        onContextMenu={(ev: MouseEvent) => {
          if (!p.menu) return;
          ev.preventDefault();
          openMenu(ev, ev.target as HTMLElement);
        }}
        onKeyDown={(ev: KeyboardEvent) => {
          if (!p.menu || !(ev.key === 'ContextMenu' || (ev.shiftKey && ev.key === 'F10'))) return;
          ev.preventDefault();
          const el = ev.target as HTMLElement;
          const box = el.getBoundingClientRect();
          openMenu({ clientX: box.left + 24, clientY: box.top + 24 }, el);
        }}
      >
        <Nodes nodes={p.items} />
      </TreeRoot>
      <PointMenu at={menuAt()} onClose={() => setMenuAt(undefined)} />
    </>
  );
});
