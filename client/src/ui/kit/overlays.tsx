/// <reference lib="dom" />
// Overlays (spec/ui.md section 3): popovers, hover cards, context menus and sheets. ui-sdk opens, places, traps
// focus and dismisses them; these give them Sparrow's look. On a phone a popover becomes a bottom sheet; a context
// menu stays by the finger, as ui-sdk keeps it.

import { For, Show } from 'solid-js';
import type { JSX } from '@solidjs/web';
import {
  Drawer,
  DrawerBackdrop,
  DrawerClose,
  DrawerContent,
  DrawerDescription,
  DrawerHandle,
  DrawerTitle,
} from '@ui-sdk/solid/drawer';
import { HoverCard as HoverCardRoot, HoverCardContent, HoverCardTrigger } from '@ui-sdk/solid/hover-card';
import { MenuContent, MenuContextTrigger, MenuItem as MenuEntry, Menu as MenuRoot, MenuSeparator } from '@ui-sdk/solid/menu';
import { Popover as PopoverRoot, PopoverContent, PopoverTitle, PopoverTrigger } from '@ui-sdk/solid/popover';
import { def } from './def.js';
import { Icon } from './kit.js';
import type { MenuItem } from './nav.js';
import { sheetOr } from './phone.js';

/** Destructive actions last, behind a line. */
export const ordered = (items: readonly MenuItem[]): MenuItem[] => [...items.filter((m) => !m.danger), ...items.filter((m) => m.danger)];

/** A menu's entries; each one's value is its index in `items`. */
function Entries(p: { items: MenuItem[] }): JSX.Element {
  return (
    <For each={p.items}>
      {(m, i) => (
        <>
          <Show when={m.danger && i() > 0 && !p.items[i() - 1]!.danger}>
            <MenuSeparator class="sp-menu__sep" />
          </Show>
          <MenuEntry value={String(i())} label={m.label} disabled={m.disabled} destructive={m.danger} class={['sp-menu__item', { 'sp-menu__item--danger': !!m.danger }]}>
            <Icon name={m.icon ?? 'command'} size="sm" />
            <span>{m.label}</span>
          </MenuEntry>
        </>
      )}
    </For>
  );
}

// An item runs once the menu has closed, so a dialog it opens takes focus from where the menu was opened.
const runLater = (items: MenuItem[]) => (value: string) => {
  setTimeout(() => items[Number(value)]?.run(), 0);
};

export const Popover = def('sparrow.popover@1', (p) => (
  <PopoverRoot open={p.open} onOpenChange={(open: boolean) => p.onOpenChange?.(open)} presentation={sheetOr('popover')}>
    <PopoverTrigger render={(t: Record<string, unknown>) => p.trigger(t)} />
    <PopoverContent class="sp-ui sp-pop" data-part="popover" side={p.side ?? 'bottom'} align="start" sideOffset={6} collisionPadding={8}>
      <Show when={p.title}>
        <PopoverTitle class="sp-pop__title">{p.title}</PopoverTitle>
      </Show>
      {p.children}
    </PopoverContent>
  </PopoverRoot>
));

export const HoverCard = def('sparrow.hover-card@1', (p) => (
  <HoverCardRoot delay={p.delay ?? 500} closeDelay={150}>
    <HoverCardTrigger render={(t: Record<string, unknown>) => p.trigger(t)} />
    <HoverCardContent class="sp-ui sp-pop sp-hover-card" data-part="hover-card" side={p.side ?? 'bottom'} align="start" sideOffset={6} collisionPadding={8}>
      {p.children}
    </HoverCardContent>
  </HoverCardRoot>
));

export const ContextMenu = def('sparrow.context-menu@1', (p) => {
  const items = () => ordered(p.items);
  return (
    <MenuRoot onAction={(v: string) => runLater(items())(v)}>
      <MenuContextTrigger class="sp-context" data-part="context-menu" tabindex={0}>
        {p.children}
      </MenuContextTrigger>
      <MenuContent class="sp-ui sp-menu" aria-label={p.label ?? 'Actions'}>
        <Entries items={items()} />
      </MenuContent>
    </MenuRoot>
  );
});

/**
 * A menu opened at a point by code, for a surface that finds its actions itself (the immersive shell's rows and
 * rails). Focus goes back to `back` when it closes.
 */
export function PointMenu(p: { at?: { x: number; y: number; items: MenuItem[]; back?: HTMLElement | null }; onClose: () => void; label?: string }): JSX.Element {
  const items = () => ordered(p.at?.items ?? []);
  return (
    <MenuRoot
      open={!!p.at}
      presentation={sheetOr('popover')}
      onOpenChange={(open: boolean) => {
        if (!open) p.onClose();
      }}
      onAction={(v: string) => runLater(items())(v)}
    >
      <MenuContent
        class="sp-ui sp-menu"
        aria-label={p.label ?? 'Actions'}
        anchor={p.at ? { x: p.at.x, y: p.at.y } : null}
        finalFocus={() => p.at?.back ?? null}
      >
        <Entries items={items()} />
      </MenuContent>
    </MenuRoot>
  );
}

export const Sheet = def('sparrow.sheet@1', (p) => (
  <Drawer
    open={p.open}
    side={p.side ?? 'bottom'}
    snapPoints={p.snapPoints}
    onOpenChange={(open: boolean) => {
      if (!open) p.onClose();
    }}
  >
    <DrawerBackdrop class="sp-ui sp-scrim" />
    <DrawerContent class="sp-ui sp-sheet" data-part="sheet" data-side={p.side ?? 'bottom'}>
      <Show when={(p.snapPoints?.length ?? 0) > 1} fallback={<span class="sp-sheet__grip" aria-hidden="true" />}>
        <DrawerHandle class="sp-sheet__handle" aria-label="Resize" />
      </Show>
      <div class="sp-sheet__head">
        <div class="sp-dialog__titles">
          <DrawerTitle class="sp-dialog__title">{p.title}</DrawerTitle>
          <Show when={p.description}>
            <DrawerDescription class="sp-dialog__sub">{p.description}</DrawerDescription>
          </Show>
        </div>
        <DrawerClose class="sp-icon-btn" aria-label="Close">
          <Icon name="x" />
        </DrawerClose>
      </div>
      <div class="sp-sheet__body">{p.children}</div>
      <Show when={p.footer}>
        <div class="sp-sheet__foot">{p.footer}</div>
      </Show>
    </DrawerContent>
  </Drawer>
));
