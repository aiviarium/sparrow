/// <reference lib="dom" />
// The console: the dense renderer, as a Solid component. A sidebar with the hub, Sparrow's own screens, the places
// modules register (nav.sidebar(), spec/ui.md 5.12) and the saved hubs; a head with the history arrows and the title;
// and the open screen or place. The logic that decides what it shows stays in hub-ui.ts and kit/nav.ts.

import { For, Show, createComponent, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from 'solid-js';
import { type JSX } from '@solidjs/web';
import { BRAND } from './common.js';
import { PlaceArea } from './kit/area.js';
import { Button, Icon, IconButton } from './kit/kit.js';
import { Kbd } from './kit/primitives.js';
import { HistoryArrows, LensSwitch, NavSidebar, Trail } from './kit/navigation.js';
import { CommandPalette, PanelRail, Split } from './kit/shell.js';
import { escLayer } from './kit/layers.js';
import { bindContextMenus, itemMenu } from './kit/menus.js';
import { paletteActions, paletteLenses, paletteSearch, type PaletteHooks } from './palette-sources.js';
import { bindNavKeys, keyTarget, typingIn, type Crumb, type HubScreenId, type NavRow, type NavSection, type Sidebar } from './kit/nav.js';
import { root } from './kit/root.js';
import { mountPerf } from './perf.js';
import { openSignIn } from './sign-in.js';
import type { HubScreen } from './immersive.js';
import type { HubContext, SavedHub } from './hub-ui.js';
import { forgetHub, hubProfiles, kindLabel } from './hub-ui.js';

const nav = root.nav;
const c = root.contributions;

export interface ConsoleProps {
  ctx: HubContext;
  /** The hub's own screens the person may open. */
  screens: () => HubScreen[];
  /** Bumped when the status may have changed: dots, transport, the hub list. */
  tick: () => number;
  /** Bumped when the open screen should load again. */
  version: () => number;
  /** The Refresh button. */
  onRefresh: () => void;
  /** The Immersive button; without it there is none. */
  onImmersive?: () => void;
  /** Set when the console is shown over an app (tab-out): a way back to it. */
  app?: { name: string; back: () => void };
}

export const dotFor = (status: string): string =>
  status === 'connected' ? 'sp-dot--live' : status === 'connecting' ? 'sp-dot--warn' : 'sp-dot--error';

/** The place ids of Sparrow's screens, as places name them in `extends`. */
const screenKey = (id: string): HubScreenId => (id === 'secrets' ? 'access' : (id as HubScreenId));

export function Console(props: ConsoleProps): JSX.Element {
  const ctx = props.ctx;
  const live = () => (props.tick(), ctx);
  const placeOpen = () => {
    const id = nav.current()?.place;
    return !!id && !!c.places.get(id);
  };
  const [view, setView] = createSignal<string>(untrack(placeOpen) ? 'place' : 'overview');
  // A screen that is no longer offered (access after losing admin) falls back to the overview.
  const shown = createMemo(() => {
    const v = view();
    return v === 'place' || props.screens().some((s) => s.id === v) ? v : 'overview';
  });
  let scroller: HTMLDivElement | undefined;
  const show = (next: string) => {
    if (next === untrack(view)) return;
    setView(next);
    if (scroller) scroller.scrollTop = 0;
  };

  // A place opened from anywhere (a module's nav.go, a link) brings the console to it, and leaving it for good
  // (its module went away) goes back to the overview.
  createEffect(placeOpen, (exists) => {
    const v = untrack(view);
    if (exists && v !== 'place') show('place');
    else if (!exists && v === 'place') show('overview');
  });
  // A new location starts at the top, as a page does.
  createEffect(
    () => nav.location(),
    () => {
      if (untrack(view) === 'place' && scroller) scroller.scrollTop = 0;
    },
  );

  const inPlace = () => shown() === 'place';
  const wrapRow = (r: NavRow): NavRow => ({
    ...r,
    current: r.current && inPlace(),
    within: r.within && inPlace(),
    open: () => {
      r.open();
      show('place');
    },
  });
  /**
   * The modules' places, marked only while the console shows a place. Untitled first section: Apps. A scope's
   * lenses are in the head with the trail, not in the sidebar.
   */
  const sidebar = createMemo((): Sidebar => {
    const s = nav.sidebar();
    return {
      ...s,
      lenses: [],
      sections: s.sections.map((sec, i) => ({
        ...sec,
        title: sec.title ?? (i === 0 && !s.up ? 'Apps' : undefined),
        current: sec.current && inPlace(),
        open: sec.open
          ? () => {
              sec.open!();
              show('place');
            }
          : undefined,
        rows: sec.rows.map(wrapRow),
      })),
    };
  });
  /** Sparrow's screens, each with the places that extend it under it (spec/ui.md 5.6). */
  const top = createMemo((): NavSection[] => [
    {
      id: 'sparrow',
      rows: props.screens().map((s) => ({
        id: s.id,
        label: s.title,
        icon: s.icon,
        current: shown() === s.id,
        open: () => show(s.id),
        entries: c.places
          .list()
          .filter((p) => p.extends === screenKey(s.id))
          .map((p) => ({
            id: p.id,
            label: p.label,
            icon: p.icon,
            current: inPlace() && nav.current()?.place === p.id,
            open: () => {
              nav.go(p.id);
              show('place');
            },
          })),
      })),
    },
  ]);

  /**
   * Where the person is (spec/ui.md 5.11), drawn in the head for every place: the screen a place extends (5.6), then
   * the place and each thing drilled into.
   */
  const crumbs = createMemo((): Crumb[] => {
    if (!inPlace()) return [];
    const trail = nav.trail();
    const ext = c.places.get(nav.location().stack[0]?.place ?? '')?.extends;
    const s = ext ? props.screens().find((x) => screenKey(x.id) === ext) : undefined;
    if (!s || s.title === trail[0]?.label) return trail;
    return [{ depth: -1, label: s.title, icon: s.icon, current: false, go: () => show(s.id) }, ...trail];
  });
  const lenses = createMemo(() => (inPlace() ? nav.lenses() : []));

  const title = () => {
    if (inPlace()) {
      const here = nav.trail().at(-1);
      return here ? (here.view ? `${here.label}: ${here.view}` : here.label) : 'Apps';
    }
    return props.screens().find((s) => s.id === shown())?.title ?? '';
  };
  const screen = () => props.screens().find((s) => s.id === shown());
  const conn = () => live().connections;
  let perfEl: HTMLElement | undefined;
  let stopPerf: (() => void) | undefined;
  onSettled(() => {
    if (perfEl) stopPerf = mountPerf(perfEl, { roundTrip: () => ctx.session?.roundTrip?.(), transport: () => ctx.transport });
  });
  onCleanup(() => stopPerf?.());

  // ---------- keys ----------
  // History, the stepper and lenses (spec/ui.md 5.10), the palette on Ctrl+K and Ctrl+Shift+P, and Ctrl+Shift+K to
  // switch hubs. In a text field or editable, Ctrl+K and Ctrl+Shift+K are the field's; Ctrl+Shift+P works everywhere
  // (5.14). What the console opens beside the view goes on the Esc stack, so Escape closes the newest first and
  // leaves a dialog's own Escape alone.
  const [palette, setPalette] = createSignal(false);
  onCleanup(bindNavKeys(nav));
  // Right-click and long press open the kit's menus, never the browser's (spec/ui.md 3.4).
  onCleanup(bindContextMenus());
  const onKey = (e: KeyboardEvent) => {
    const mod = (e.ctrlKey || e.metaKey) && !e.altKey;
    if (!mod || e.defaultPrevented || e.isComposing) return;
    const k = e.key.toLowerCase();
    if (e.shiftKey && k === 'p') {
      e.preventDefault();
      setPalette(true);
    } else if (k === 'k' && !typingIn(keyTarget(e))) {
      e.preventDefault();
      if (!e.shiftKey) setPalette(true);
      else if (conn()) openSignIn(ctx);
    }
  };
  window.addEventListener('keydown', onKey);
  onCleanup(() => window.removeEventListener('keydown', onKey));
  createEffect(
    () => (inPlace() ? nav.panel() : undefined),
    (id) => (id ? escLayer(() => nav.closePanel()) : undefined),
  );
  createEffect(
    () => (inPlace() && nav.side() ? 1 : 0),
    (on) => (on ? escLayer(() => nav.closeSide()) : undefined),
  );

  // ---------- the palette ----------
  const hooks: PaletteHooks = {
    ctx,
    screens: () => props.screens(),
    openScreen: (id) => show(id),
    openPlace: (id) => (nav.go(id), show('place')),
    openRecord: (ref, place) => (nav.open(ref, { place }), show('place')),
    swap: props.onImmersive ? { label: 'Immersive view', icon: 'expand', run: () => props.onImmersive!() } : undefined,
    onRefresh: () => props.onRefresh(),
  };
  const search = paletteSearch(hooks);
  const actions = () => paletteActions(hooks);
  const panels = createMemo(() => (inPlace() ? nav.panelsFor().map((x) => ({ id: x.id, label: x.label, icon: x.icon, at: x.side })) : []));

  const sidebarEl = (
    <aside class="sp-sidebar">
        <div class="sp-sidebar__brand">
          <img src={BRAND.lockup} alt="Sparrow" />
        </div>
        <div
          class="sp-perf"
          hidden
          ref={(el) => (perfEl = el)}
        />
        <div class="sp-sidebar__body">
          <HubButton ctx={ctx} live={live} />
          <NavSidebar sidebar={sidebar()} top={top()} label="Views" />
          <Show when={conn()}>
            <Hubs ctx={ctx} live={live} />
          </Show>
        </div>
        <Show when={conn()}>
          <div class="sp-sidebar__foot">
            <Button variant="primary" icon="plus" onClick={() => openSignIn(ctx)}>
              Connect a hub
            </Button>
          </div>
        </Show>
      </aside>
  );
  const mainEl = (
      <section class="sp-main">
        <header class="sp-main__head">
          <HistoryArrows behind={nav.stops().behind} ahead={nav.stops().ahead} onBack={() => nav.back()} onForward={() => nav.forward()} />
          <Show when={inPlace()} fallback={<h1 class="sp-main__title">{title()}</h1>}>
            <h1 class="sp-sr-only">{title()}</h1>
            <Trail crumbs={crumbs()} stepper={nav.stepper()} label="Location" />
            <LensSwitch lenses={lenses()} label="Lens" />
          </Show>
          <div class="sp-main__end">
            <IconButton icon="search" size="sm" label="Search" shortcut="mod+k" onClick={() => setPalette(true)} />
            {/* Quiet icons, so the trail and the lenses keep the room. */}
            <Show when={props.onImmersive}>
              <IconButton icon="expand" size="sm" label="Immersive" shortcut="mod+b" onClick={() => props.onImmersive!()} />
            </Show>
            <IconButton icon="refresh" size="sm" label="Refresh" onClick={() => props.onRefresh()} />
            <Show when={conn()}>
              <Button size="sm" onClick={() => openSignIn(ctx)}>
                Switch hub <Kbd keys="mod+shift+k" />
              </Button>
            </Show>
            <Show when={props.app}>
              {(app) => (
                <Button variant="primary" size="sm" onClick={() => app().back()}>
                  Back to {app().name} <Kbd>Esc</Kbd>
                </Button>
              )}
            </Show>
          </div>
        </header>
        <div class="sp-main__row">
        <div class="sp-main__body" ref={(el) => (scroller = el)}>
          <div class="sp-main__inner">
            <Show
              when={inPlace()}
              fallback={
                <Show when={screen()} keyed>
                  {(s) =>
                    createComponent(s.view, {
                      ctx,
                      get version() {
                        return props.version();
                      },
                    })
                  }
                </Show>
              }
            >
              <PlaceArea />
            </Show>
          </div>
        </div>
        <PanelRail panels={panels()} open={nav.panel()} onToggle={(id) => (nav.panel() === id ? nav.closePanel() : nav.openPanel(id))} />
        </div>
      </section>
  );

  return (
    <div class="sp-workspace__row">
      <Split id="console" size="240px" min="200px" max="420px" label="Resize the sidebar" first={sidebarEl} second={mainEl} />
      <CommandPalette open={palette()} onClose={() => setPalette(false)} search={search} actions={actions()} lenses={paletteLenses()} placeholder="Go to, search, or > for commands" />
    </div>
  );
}

/** The hub in use, with its status: opens the sign-in flow to switch. */
function HubButton(p: { ctx: HubContext; live: () => HubContext }): JSX.Element {
  const hub = () => p.live().hub;
  return (
    <button type="button" class="sp-hub" disabled={!p.live().connections} title={hub()?.url} onClick={() => openSignIn(p.ctx)}>
      <span class="sp-hub__mark">
        <img src={BRAND.icon} alt="" />
        <span class={['sp-dot', dotFor(p.live().status)]} />
      </span>
      <span class="sp-hub__text">
        <span class="sp-hub__name">{hub()?.name}</span>
        <span class="sp-hub__sub">
          {p.live().transport} · {hub()?.user?.name ?? hub()?.principal}
        </span>
      </span>
      <Show when={p.live().connections}>
        <span class="sp-hub__chev">
          <Icon name="chevrons" size="sm" />
        </span>
      </Show>
    </button>
  );
}

/** This computer's hub and the saved ones: pick one to switch, or forget it. */
function Hubs(p: { ctx: HubContext; live: () => HubContext }): JSX.Element {
  const conn = () => p.live().connections!;
  const remote = () => !!p.live().hub?.remote;
  const dot = () => ['sp-dot', dotFor(p.live().status)];
  const pick = (h: SavedHub, current: boolean) => {
    if (current) return;
    // A hub saved without a sign-in goes through the sign-in flow instead of failing.
    if (h.signedIn === false && h.baseUrl) openSignIn(p.ctx, { hub: { url: h.baseUrl, name: h.name } });
    else void conn().selectProfile(h.id);
  };
  return (
    <nav class="sp-nav" aria-label="Hubs">
      <div class="sp-nav__label">Hubs</div>
      <Show when={p.live().local}>
        <button type="button" class="sp-nav__item" aria-current={remote() ? undefined : 'page'} onClick={() => remote() && void conn().useLocal()}>
          <span class={remote() ? 'sp-dot sp-dot--idle' : dot()} />
          <span class="sp-nav__text">This computer</span>
          <span class="sp-nav__meta">embedded</span>
        </button>
      </Show>
      <For each={hubProfiles(conn().profiles)}>
        {(h) => {
          const current = () => h.id === conn().activeProfileId && (remote() || h.kind !== 'direct');
          return (
            <div
              class="sp-nav__row"
              ref={itemMenu(
                () => [
                  ...(current() ? [] : [{ label: h.signedIn === false ? 'Sign in' : 'Switch to it', run: () => pick(h, false) }]),
                  { label: 'Forget', danger: true, run: () => void forgetHub(p.ctx, h) },
                ],
                { label: `${h.name} actions` },
              )}
            >
              <button type="button" class="sp-nav__item" title={h.baseUrl ?? h.peer?.url ?? ''} aria-current={current() ? 'page' : undefined} onClick={() => pick(h, current())}>
                <span class={current() ? dot() : 'sp-dot sp-dot--idle'} />
                <span class="sp-nav__text">{h.name}</span>
                <span class="sp-nav__meta">{h.signedIn === false ? 'signed out' : kindLabel(h.kind)}</span>
              </button>
              <span class="sp-nav__action">
                <IconButton icon="x" size="sm" label={`Forget ${h.name}`} onClick={() => void forgetHub(p.ctx, h)} />
              </span>
            </div>
          );
        }}
      </For>
    </nav>
  );
}

export interface PillProps {
  status: () => string;
  /** While Sparrow is in front. */
  hidden?: () => boolean;
  onOpen: () => void;
}

/** The corner pill of an app that owns the window: Sparrow, its status, and Ctrl+. to tab out. */
export function SwitcherPill(p: PillProps): JSX.Element {
  return (
    <button type="button" class="sp-ui sp-fab" title="Sparrow (Ctrl+.)" hidden={p.hidden?.()} onClick={() => p.onOpen()}>
      <img src={BRAND.pixel} alt="" />
      <span class={['sp-dot', dotFor(p.status())]} />
      <span>Sparrow</span>
      <Kbd keys="mod+." />
    </button>
  );
}
