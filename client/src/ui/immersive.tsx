/// <reference lib="dom" />
// The immersive renderer: Sparrow's default look, a quiet full-screen home layer in the manner of a TV's. One stage
// shows one thing at a time and depth replaces navigation: home, a place, a thing's card, then a lens or the dense
// sheet. It draws the same places, views and commands as the console (spec/ui.md section 5), which stays the
// fallback for screens that are not used this way; Ctrl+B swaps between the two.

import { For, Show, createEffect, createMemo, createSignal, onCleanup, onSettled, untrack } from 'solid-js';
import { type JSX } from '@solidjs/web';
import { BRAND, ICONS, errText } from './common.js';
import { Guarded, PlaceLayer, SegmentView } from './kit/area.js';
import type { HubScreenId, MenuItem, Place, PlaceRecord, Ref, Segment, Tone } from './kit/nav.js';
import { root } from './kit/root.js';
import { phone } from './kit/phone.js';
import { edgeSwipe, longPress } from './kit/gestures.js';
import { openSignIn } from './sign-in.js';
import type { HubContext, SavedHub } from './hub-ui.js';
import { hubProfiles } from './hub-ui.js';

const nav = root.nav;
const c = root.contributions;

/** A screen of the hub itself (overview, nodes, access, settings), drawn by the console's renderers. */
export interface HubScreen {
  id: string;
  title: string;
  icon: string;
  sub: string;
  /** Its name among the tabs of the places that extend it. */
  tab?: string;
  render: (el: HTMLElement, ctx: HubContext) => Promise<void>;
}

export interface ImmersiveOptions {
  ctx: HubContext;
  /** The hub's own screens the person may open. */
  screens: () => HubScreen[];
  /** Ctrl+B and the Console button. */
  onConsole: () => void;
  /** Set when the immersive layer is shown over an app (tab-out): a way back to it. */
  app?: { name: string; back: () => void };
}

export interface ImmersiveHandle {
  /** The context changed: status redraws, and the open hub screen too when `data` is set. */
  refresh(data: boolean): void;
}

type Screen = { kind: 'home' } | { kind: 'hub'; id: string } | { kind: 'nav' };

interface Recent {
  key: string;
  label: string;
  icon?: string;
  place: string;
  ref?: Ref;
}

const RECENT_KEY = 'sparrow.ui.recent';
const loadRecent = (): Recent[] => {
  try {
    const v = JSON.parse(localStorage.getItem(RECENT_KEY) || '[]');
    return Array.isArray(v) ? v.slice(0, 8) : [];
  } catch {
    return [];
  }
};

function Ic(props: { name?: string; lg?: boolean }): JSX.Element {
  return (
    <svg
      class={['sp-icon', { 'sp-imm-icon--lg': props.lg }]}
      viewBox="0 0 24 24"
      aria-hidden="true"
      innerHTML={ICONS[props.name ?? ''] ?? ICONS.circle ?? '<circle cx="12" cy="12" r="9"/>'}
    />
  );
}

/** An icon if the name is one we draw, else the label's first letter. */
function Mark(props: { icon?: string; label: string; tone?: Tone }): JSX.Element {
  return (
    <span class="sp-imm-mark" data-tone={props.tone}>
      <Show when={props.icon && ICONS[props.icon]} fallback={<span class="sp-imm-mark__letter">{(props.label || '?').slice(0, 1).toUpperCase()}</span>}>
        <Ic name={props.icon} />
      </Show>
    </span>
  );
}

// Up to two letters of a name, for an avatar without a picture.
const initials = (name: string) =>
  name
    .split(/\s+/)
    .filter(Boolean)
    .slice(0, 2)
    .map((w) => [...w][0])
    .join('');
const dotClass = (tone?: Tone | string) => `sp-imm-dot${tone && tone !== 'neutral' ? ` sp-imm-dot--${tone}` : ''}`;
const statusTone = (s: string): Tone => (s === 'connected' ? 'ok' : s === 'connecting' || s === 'reconnecting' ? 'warn' : 'danger');

function Kbd(props: { children: JSX.Element }): JSX.Element {
  return <span class="sp-kbd">{props.children}</span>;
}

/** Moves focus to the nearest [data-nav] element in a direction, by the centres of their boxes. */
function spatial(scope: HTMLElement, dir: 'ArrowUp' | 'ArrowDown' | 'ArrowLeft' | 'ArrowRight'): boolean {
  const items = Array.from(scope.querySelectorAll<HTMLElement>('[data-nav]')).filter((e) => e.offsetParent !== null && !e.hasAttribute('disabled'));
  if (!items.length) return false;
  const cur = document.activeElement as HTMLElement | null;
  if (!cur || !items.includes(cur)) {
    items[0]!.focus();
    return true;
  }
  const r = cur.getBoundingClientRect();
  const cx = r.left + r.width / 2;
  const cy = r.top + r.height / 2;
  let best: HTMLElement | undefined;
  let bestScore = Infinity;
  for (const e of items) {
    if (e === cur) continue;
    const b = e.getBoundingClientRect();
    const dx = b.left + b.width / 2 - cx;
    const dy = b.top + b.height / 2 - cy;
    const ok = dir === 'ArrowUp' ? dy < -4 : dir === 'ArrowDown' ? dy > 4 : dir === 'ArrowLeft' ? dx < -4 : dx > 4;
    if (!ok) continue;
    const along = dir === 'ArrowUp' || dir === 'ArrowDown' ? Math.abs(dy) : Math.abs(dx);
    const across = dir === 'ArrowUp' || dir === 'ArrowDown' ? Math.abs(dx) : Math.abs(dy);
    const score = along + across * 2;
    if (score < bestScore) {
      bestScore = score;
      best = e;
    }
  }
  best?.focus();
  return !!best;
}

const typing = (t: EventTarget | null) => t instanceof HTMLElement && (t.isContentEditable || /^(INPUT|TEXTAREA|SELECT)$/.test(t.tagName));
const looksLikeHub = (s: string) => /^(sparrow:\/\/|https?:\/\/)/i.test(s) || /^[\w.-]+\.[a-z]{2,}(:\d+)?(\/.*)?$/i.test(s) || /^[\w.-]+:\d+$/.test(s);

interface Result {
  group: string;
  label: string;
  sub?: string;
  icon?: string;
  run: () => void;
}

export function Immersive(props: ImmersiveOptions & { handle: (h: ImmersiveHandle) => void }): JSX.Element {
  const ctx = props.ctx;
  const [tick, setTick] = createSignal(0);
  const [dataTick, setDataTick] = createSignal(0);
  const live = () => (tick(), ctx);
  props.handle({
    refresh(data) {
      setTick((n) => n + 1);
      if (data) setDataTick((n) => n + 1);
    },
  });

  const placeExists = () => {
    const id = nav.current()?.place;
    return !!id && !!c.places.get(id);
  };
  const [screen, setScreen] = createSignal<Screen>(untrack(placeExists) ? { kind: 'nav' } : { kind: 'home' });
  const [query, setQuery] = createSignal('');
  const [sel, setSel] = createSignal(0);
  const [lens, setLens] = createSignal<string | undefined>(untrack(() => nav.current()?.view));
  const [details, setDetails] = createSignal(false);
  const [recent, setRecent] = createSignal<Recent[]>(loadRecent());
  let rootEl!: HTMLDivElement;
  let omni: HTMLInputElement | undefined;

  const remember = (r: Recent) => {
    const next = [r, ...recent().filter((x) => x.key !== r.key)].slice(0, 8);
    setRecent(next);
    try {
      localStorage.setItem(RECENT_KEY, JSON.stringify(next));
    } catch {}
  };

  // Navigation that modules start (nav.go, nav.open) brings the stage to it.
  createEffect(
    () => {
      const seg = nav.current();
      return seg && c.places.get(seg.place) ? `${seg.place}\u0000${seg.ref?.kind ?? ''}\u0000${seg.ref?.id ?? ''}` : '';
    },
    (key) => {
      if (!key) {
        if (screen().kind === 'nav') setScreen({ kind: 'home' });
        return;
      }
      setScreen({ kind: 'nav' });
      setLens(nav.current()?.view);
      setDetails(false);
      const seg = nav.current()!;
      const place = c.places.get(seg.place)!;
      remember(
        seg.ref
          ? { key: `r:${seg.place}:${seg.ref.kind}:${seg.ref.id}`, label: seg.ref.label ?? seg.ref.id, icon: place.icon, place: seg.place, ref: seg.ref }
          : { key: `p:${seg.place}`, label: place.label, icon: place.icon, place: seg.place },
      );
    },
  );

  const goHome = () => {
    setScreen({ kind: 'home' });
    setQuery('');
  };
  const goPlace = (id: string) => {
    nav.go(id);
    setScreen({ kind: 'nav' });
    setLens(undefined);
    setDetails(false);
  };
  const openRef = (ref: Ref, place: string) => {
    nav.open(ref, { place });
    setScreen({ kind: 'nav' });
  };
  const openHub = (id: string) => {
    setScreen({ kind: 'hub', id });
    setQuery('');
    const s = props.screens().find((x) => x.id === id);
    if (s) remember({ key: `h:${id}`, label: s.title, icon: s.icon, place: `hub:${id}` });
  };

  // Places that extend one of Sparrow's own screens (spec/ui.md 5.6) are tabs of it, not apps of their own.
  const screenKey = (id: string): HubScreenId => (id === 'secrets' ? 'access' : (id as HubScreenId));
  type Member = { kind: 'hub'; id: string; label: string } | { kind: 'place'; id: string; label: string };
  /** A screen of Sparrow's and the places that extend it, in the order their tabs show. */
  const family = (key: HubScreenId): Member[] => {
    const h = props.screens().find((x) => screenKey(x.id) === key);
    const ext = c.places
      .list()
      .filter((p) => p.extends === key)
      .sort((a, b) => (a.order ?? 0) - (b.order ?? 0));
    const before = ext.filter((p) => (p.order ?? 0) < 0).map((p): Member => ({ kind: 'place', id: p.id, label: p.label }));
    const after = ext.filter((p) => (p.order ?? 0) >= 0).map((p): Member => ({ kind: 'place', id: p.id, label: p.label }));
    return [...before, ...(h ? [{ kind: 'hub' as const, id: h.id, label: h.tab ?? h.title }] : []), ...after];
  };
  const openMember = (m: Member) => (m.kind === 'hub' ? openHub(m.id) : goPlace(m.id));
  /** Opens a screen of Sparrow's at its first tab. */
  const openScreen = (key: HubScreenId) => {
    const first = family(key)[0];
    if (first) openMember(first);
  };

  const seg = () => (screen().kind === 'nav' ? nav.current() : undefined);
  const place = () => {
    const s = seg();
    return s ? c.places.get(s.place) : undefined;
  };
  const views = createMemo(() => nav.viewsFor(seg()));
  const records = createMemo(() => place()?.records?.() ?? []);
  const record = createMemo(() => {
    const r = seg()?.ref;
    return r ? records().find((x) => x.ref.kind === r.kind && x.ref.id === r.id) : undefined;
  });

  /** One step up the depth: lens to card, card to place, place to home. */
  const up = (): boolean => {
    if (query()) {
      setQuery('');
      return true;
    }
    const sc = screen();
    if (sc.kind === 'hub') {
      goHome();
      return true;
    }
    if (sc.kind === 'nav') {
      if (details()) {
        setDetails(false);
        return true;
      }
      if (nav.location().stack.length > 1) {
        nav.up();
        return true;
      }
      goHome();
      return true;
    }
    if (props.app) {
      props.app.back();
      return true;
    }
    return false;
  };

  // ---------- omnibar ----------

  const results = createMemo<Result[]>(() => {
    const raw = query().trim();
    const s = raw.toLowerCase();
    if (!s) return [];
    const has = (x?: string) => !!x && x.toLowerCase().includes(s);
    const out: Result[] = [];
    if (looksLikeHub(raw) && ctx.connections) {
      out.push({
        group: 'Connect',
        label: `Connect to ${raw}`,
        sub: raw.startsWith('sparrow://') ? 'Invite link' : 'Hub address',
        icon: 'link',
        run: () => openSignIn(ctx, raw.startsWith('sparrow://') ? { link: raw } : { hub: { url: /^https?:/.test(raw) ? raw : `https://${raw}` } }),
      });
    }
    for (const p of c.places.list()) if (has(p.label)) out.push({ group: 'Places', label: p.label, sub: p.group, icon: p.icon, run: () => goPlace(p.id) });
    for (const p of c.places.list()) {
      for (const r of p.records?.() ?? []) {
        if (has(r.label) || has(r.meta)) out.push({ group: p.label, label: r.label, sub: r.meta, icon: r.icon ?? p.icon, run: () => openRef(r.ref, p.id) });
      }
    }
    for (const h of props.screens()) if (has(h.title)) out.push({ group: 'Hub', label: h.title, sub: h.sub, icon: h.icon, run: () => openHub(h.id) });
    for (const cmd of c.commands.list()) {
      if (cmd.when?.() !== false && has(cmd.label)) out.push({ group: 'Commands', label: cmd.label, sub: cmd.shortcut, icon: cmd.icon ?? 'command', run: () => cmd.run() });
    }
    for (const p of hubProfiles(ctx.connections?.profiles)) {
      if (has(p.name) || has(p.baseUrl)) out.push({ group: 'Hubs', label: p.name, sub: p.baseUrl, icon: 'globe', run: () => pickHub(p) });
    }
    return out.slice(0, 40);
  });

  const pickHub = (p: SavedHub) => {
    const conn = ctx.connections;
    if (!conn) return;
    if (p.signedIn === false && p.baseUrl) openSignIn(ctx, { hub: { url: p.baseUrl, name: p.name } });
    else void conn.selectProfile(p.id).catch((e) => root.overlays.toast({ title: `Could not switch to ${p.name}`, description: errText(e), tone: 'danger' }));
  };

  const runResult = (r: Result | undefined) => {
    if (!r) return;
    setQuery('');
    r.run();
  };

  const onOmniKey = (e: KeyboardEvent) => {
    const n = results().length;
    if (e.key === 'ArrowDown') {
      e.preventDefault();
      setSel((i) => Math.min(n - 1, i + 1));
    } else if (e.key === 'ArrowUp') {
      e.preventDefault();
      setSel((i) => Math.max(0, i - 1));
    } else if (e.key === 'Enter') {
      e.preventDefault();
      runResult(results()[sel()]);
    } else if (e.key === 'Escape') {
      e.preventDefault();
      if (query()) setQuery('');
      else omni?.blur();
    }
  };

  const focusOmni = () => {
    if (screen().kind !== 'home') goHome();
    queueMicrotask(() => omni?.focus());
  };

  // ---------- actions menu ----------

  // A record's actions open where it was right-clicked, or with the menu key or Shift F10 on it. Nothing shows
  // them otherwise, so rows and rails stay quiet. A module's own content keeps its right-click.
  type MenuAt = { x: number; y: number; items: MenuItem[]; back: HTMLElement | null };
  const [menuAt, setMenuAt] = createSignal<MenuAt>();
  const menus = new WeakMap<Element, () => MenuItem[]>();
  const menuHost = (items: () => MenuItem[]) => (el: HTMLElement) => {
    menus.set(el, items);
    longPress(el, (at, target) => {
      const list = menuFor(target as Element | null);
      if (list.length) openMenu(list, at.x, at.y, (target as Element | null)?.closest<HTMLElement>('[data-nav]') ?? null);
    });
  };
  const menuFor = (from: Element | null): MenuItem[] => {
    if (!from || from.closest('.sp-imm-surface')) return [];
    for (let el: Element | null = from; el && el !== rootEl; el = el.parentElement) {
      const f = menus.get(el);
      if (f) return f();
    }
    return [];
  };
  const openMenu = (items: MenuItem[], x: number, y: number, back: HTMLElement | null = document.activeElement as HTMLElement | null) => {
    setMenuAt({ x, y, items: [...items.filter((m) => !m.danger), ...items.filter((m) => m.danger)], back });
  };
  const closeMenu = (refocus: boolean) => {
    const back = menuAt()?.back;
    setMenuAt(undefined);
    if (refocus) back?.focus();
  };
  const onContextMenu = (e: MouseEvent) => {
    const items = menuFor(e.target as Element);
    if (!items.length) return;
    e.preventDefault();
    openMenu(items, e.clientX, e.clientY, (e.target as Element).closest<HTMLElement>('[data-nav]'));
  };

  // ---------- keys ----------

  const [keysShown, setKeysShown] = createSignal(false);
  const onThing = () => !!seg()?.ref;

  const onKey = (e: KeyboardEvent) => {
    const active = document.activeElement;
    // Only while the stage has focus: a dialog or flow that took it handles its own keys.
    if (active && active !== document.body && !rootEl.contains(active)) return;
    const mod = e.ctrlKey || e.metaKey;
    if (mod && !e.shiftKey && e.key.toLowerCase() === 'b') {
      e.preventDefault();
      props.onConsole();
      return;
    }
    if (mod && !e.shiftKey && e.key.toLowerCase() === 'k') {
      e.preventDefault();
      focusOmni();
      return;
    }
    if (props.app && mod && e.key === '.') {
      e.preventDefault();
      props.app.back();
      return;
    }
    if (typing(e.target) || mod || e.altKey) return;
    if (keysShown()) {
      if (e.key === 'Escape' || e.key === '?') {
        e.preventDefault();
        setKeysShown(false);
      }
      return;
    }
    if (e.key === 'ContextMenu' || (e.shiftKey && e.key === 'F10')) {
      const items = menuFor(active);
      if (items.length && active instanceof HTMLElement) {
        e.preventDefault();
        const r = active.getBoundingClientRect();
        openMenu(items, r.left + 12, r.bottom - 4);
      }
      return;
    }
    // Inside a module's or the hub's own content, keys are theirs.
    if (active instanceof HTMLElement && active.closest('.sp-imm-surface')) {
      if (e.key === 'Escape' && up()) e.preventDefault();
      return;
    }
    if (e.key === '?') {
      e.preventDefault();
      setKeysShown(true);
      return;
    }
    if (e.key === 'Escape' || e.key === 'Backspace') {
      if (up()) e.preventDefault();
      return;
    }
    const s = seg();
    if (e.key.startsWith('Arrow')) {
      if (spatial(rootEl, e.key as 'ArrowUp')) e.preventDefault();
      return;
    }
    if (onThing() && /^[1-9]$/.test(e.key)) {
      const v = views()[Number(e.key) - 1];
      if (v) {
        e.preventDefault();
        setLens(v.id);
      }
      return;
    }
    if (s && !s.ref && (e.key === 'd' || e.key === 'D')) {
      e.preventDefault();
      setDetails((x) => !x);
      return;
    }
    if (screen().kind === 'home' && e.key.length === 1 && /\S/.test(e.key)) {
      // Typing on home starts a search.
      omni?.focus();
    }
  };
  window.addEventListener('keydown', onKey);
  // Marks the area that scrolls for a moment, so its scrollbar shows only then.
  const scrolling = new Map<Element, ReturnType<typeof setTimeout>>();
  const onScroll = (e: Event) => {
    const el = e.target;
    if (!(el instanceof HTMLElement) || !el.matches('.sp-imm__stage, .sp-imm-view')) return;
    el.classList.add('sp-imm--scrolling');
    clearTimeout(scrolling.get(el));
    scrolling.set(
      el,
      setTimeout(() => {
        el.classList.remove('sp-imm--scrolling');
        scrolling.delete(el);
      }, 900),
    );
  };
  document.addEventListener('scroll', onScroll, true);
  onCleanup(() => {
    document.removeEventListener('scroll', onScroll, true);
    for (const t of scrolling.values()) clearTimeout(t);
  });
  onCleanup(() => window.removeEventListener('keydown', onKey));
  onSettled(() => {
    if (props.app) omni?.focus();
  });

  // ---------- chrome ----------

  const crumbs = createMemo(() => {
    const out: { label: string; run?: () => void }[] = [];
    const sc = screen();
    if (sc.kind === 'hub') out.push({ label: props.screens().find((x) => x.id === sc.id)?.title ?? sc.id });
    if (sc.kind === 'nav') {
      const stack = nav.location().stack;
      const ext = stack[0] ? c.places.get(stack[0].place)?.extends : undefined;
      const h = ext ? props.screens().find((x) => screenKey(x.id) === ext) : undefined;
      const own = stack[0] ? c.places.get(stack[0].place)?.label : undefined;
      if (ext && (h?.title ?? ext) !== own) out.push({ label: h?.title ?? ext, run: () => openScreen(ext) });
      stack.forEach((s, i) => {
        const label = s.ref ? s.ref.label ?? s.ref.id : c.places.get(s.place)?.label ?? s.place;
        out.push({ label, run: i === stack.length - 1 ? undefined : () => nav.upTo(i) });
      });
    }
    return out;
  });

  const keyList = createMemo(() => {
    const s = seg();
    const out: string[][] = [['Ctrl K', 'Search'], ['Arrows', 'Move'], ['Enter', 'Open'], ['Esc', 'Up']];
    out.push(['Menu', 'Actions (or right-click)']);
    if (s?.ref) out.push(['1–9', 'A view']);
    else if (s) out.push(['D', 'Everything in the place']);
    out.push(['Ctrl B', 'Console']);
    if (props.app) out.push(['Ctrl .', `Back to ${props.app.name}`]);
    out.push(['?', 'These keys']);
    return out;
  });

  // The view a thing shows is not part of the key: switching views changes the content, not the screen.
  const stageKey = createMemo(() => {
    const sc = screen();
    const s = seg();
    return sc.kind === 'nav' ? `n:${s?.place}:${s?.ref?.kind ?? ''}:${s?.ref?.id ?? ''}:${details()}` : sc.kind === 'hub' ? `h:${sc.id}` : 'home';
  });

  const hub = () => live().hub;
  const status = () => live().status;
  // On a thing, the top bar names the view it shows, with the thing beneath, so the view gets the whole stage.
  const titled = createMemo(() => {
    if (screen().kind !== 'nav' || !onThing()) return undefined;
    const v = views().find((x) => x.id === lens()) ?? views()[0];
    return v ? { title: v.label, sub: record()?.label ?? seg()?.ref?.id } : undefined;
  });

  const onPhone = () => phone();
  /** Where the phone's bottom bar marks you: home, a hub screen's family, or nothing (a place of its own). */
  const tabAt = createMemo(() => {
    const sc = screen();
    if (sc.kind === 'home') return 'home';
    if (sc.kind === 'hub') return screenKey(sc.id);
    const ext = c.places.get(nav.location().stack[0]?.place ?? '')?.extends;
    return ext ?? '';
  });
  let stageEl!: HTMLElement;
  const [swipe, setSwipe] = createSignal(0);
  onSettled(() =>
    edgeSwipe(stageEl, {
      enabled: () => onPhone() && screen().kind !== 'home',
      onProgress: setSwipe,
      onBack: () => up(),
    }),
  );

  return (
    <div class={['sp-imm', { 'sp-imm--over': !!props.app, 'sp-imm--phone': onPhone() }]} ref={rootEl} onContextMenu={onContextMenu}>
      <div class="sp-imm__glow" aria-hidden="true" />
      <header class="sp-imm__top">
        <div class="sp-imm__corner">
          <Show when={onPhone() && screen().kind !== 'home'}>
            <button type="button" class="sp-imm__back" aria-label="Back" onClick={() => up()} data-nav>
              <Ic name="chevron-left" lg />
            </button>
          </Show>
          <button type="button" class="sp-imm__logo" title="Home" onClick={goHome} data-nav>
            <img src={BRAND.icon} alt="Sparrow home" />
          </button>
          <nav class="sp-imm__crumbs" aria-label="Location">
            <For each={crumbs()}>
              {(cr) => (
                <>
                  <Ic name="chevron-right" />
                  <Show when={cr.run} fallback={<span aria-current="page">{cr.label}</span>}>
                    <button type="button" onClick={() => cr.run!()}>
                      {cr.label}
                    </button>
                  </Show>
                </>
              )}
            </For>
          </nav>
        </div>
        <Show when={titled()}>
          {(t) => (
            <div class="sp-imm__title">
              <b>{t().title}</b>
              <Show when={t().sub}>
                <span>{t().sub}</span>
              </Show>
            </div>
          )}
        </Show>
        <div class="sp-imm__corner sp-imm__corner--end">
          <Show when={screen().kind !== 'home' && !onPhone()}>
            <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" onClick={() => up()}>
              <Ic name="back" />
              Back
            </button>
          </Show>
          <Show when={!onPhone()}>
            <button type="button" class="sp-btn sp-btn--ghost sp-btn--sm" onClick={() => props.onConsole()} title="Console (Ctrl B)">
              <Ic name="sidebar" />
              Console
            </button>
          </Show>
          <Show when={props.app}>
            {(app) => (
              <button type="button" class="sp-btn sp-btn--primary sp-btn--sm" onClick={() => app().back()}>
                Back to {app().name}
                <span class="sp-kbd sp-imm-kbd--on">Esc</span>
              </button>
            )}
          </Show>
        </div>
      </header>

      <main
        class={['sp-imm__stage', { 'sp-imm__stage--fill': screen().kind === 'nav' && onThing(), 'sp-imm__stage--swiping': swipe() > 0 }]}
        ref={stageEl}
        style={swipe() > 0 ? { '--imm-swipe': `${swipe()}px` } : undefined}
      >
        <Show when={stageKey()} keyed>
          {(_key) => (
            // Each screen starts at the top, as a new page does.
            <div class="sp-imm__in" ref={(el) => queueMicrotask(() => el.parentElement?.scrollTo(0, 0))}>
              <Show when={screen().kind === 'home'}>
                <Home />
              </Show>
              <Show when={screen().kind === 'hub' ? (screen() as { id: string }).id : undefined} keyed>
                {(id) => <HubSheet id={id} />}
              </Show>
              <Show when={screen().kind === 'nav' && seg()}>
                {(s) => (
                  <Show when={s().ref} fallback={<PlaceStage />}>
                    <Thing />
                  </Show>
                )}
              </Show>
            </div>
          )}
        </Show>
        <Show when={keysShown()}>
          <div class="sp-imm-keys" onClick={() => setKeysShown(false)}>
            <div class="sp-imm-keys__box" role="dialog" aria-label="Keys">
              <h3>Keys</h3>
              <For each={keyList()}>
                {(k) => (
                  <>
                    <Kbd>{k[0]}</Kbd>
                    <span>{k[1]}</span>
                  </>
                )}
              </For>
            </div>
          </div>
        </Show>
      </main>
      <Show when={onPhone()}>
        <nav class="sp-imm-tabbar" aria-label="Main">
          <button type="button" class="sp-imm-tabbar__item" aria-current={tabAt() === 'home' && !query() ? 'page' : undefined} onClick={goHome}>
            <Ic name="home" lg />
            <span>Home</span>
          </button>
          <button type="button" class="sp-imm-tabbar__item" onClick={focusOmni}>
            <Ic name="search" lg />
            <span>Search</span>
          </button>
          <For each={props.screens().filter((h) => screenKey(h.id) === h.id).slice(0, 3)}>
            {(h) => (
              <button type="button" class="sp-imm-tabbar__item" aria-current={tabAt() === h.id ? 'page' : undefined} onClick={() => openScreen(screenKey(h.id))}>
                <Ic name={h.icon} lg />
                <span>{h.title}</span>
              </button>
            )}
          </For>
        </nav>
      </Show>
      <Show when={menuAt()} keyed>
        {(m) => <ActionsMenu at={m} />}
      </Show>
    </div>
  );

  // ---------- screens ----------

  function Home(): JSX.Element {
    const apps = () => c.places.list().filter((p) => !p.extends && p.section !== 'manage');
    // The hub's own screens, then the places listed with them, and a place extending a screen this shell does not
    // offer (settings in a browser) in its stead.
    const manage = () => {
      const keys = new Set(props.screens().map((h) => screenKey(h.id)));
      const places = c.places.list();
      const orphans = new Map<string, Place>();
      for (const p of places) if (p.extends && !keys.has(p.extends) && !orphans.has(p.extends)) orphans.set(p.extends, p);
      return [
        ...props.screens().map((h) => ({ id: h.id, title: h.title, sub: h.sub, icon: h.icon, run: () => openScreen(screenKey(h.id)) })),
        ...[...orphans.values(), ...places.filter((p) => p.section === 'manage' && !p.extends)].map((p) => ({
          id: p.id,
          title: p.label,
          sub: p.count?.() !== undefined ? `${p.count!()} ${p.count!() === 1 ? 'item' : 'items'}` : '',
          icon: p.icon ?? 'grid',
          run: () => goPlace(p.id),
        })),
      ];
    };
    const conn = () => live().connections;
    const remote = () => !!hub()?.remote;
    return (
      <div class="sp-imm-home">
        <div class="sp-imm-hero">
          <img class="sp-imm-hero__mark" src={BRAND.icon} alt="" />
          <h1>{hub()?.name ?? 'Sparrow'}</h1>
          <p>
            <span class={dotClass(statusTone(status()))} />
            {status()}
            <span class="sp-faint">·</span>
            {live().transport}
            <Show when={hub()?.principal}>
              <span class="sp-faint">·</span>
              <span class="sp-imm-who" title={hub()!.principal}>
                <Show when={hub()?.user?.name || hub()?.user?.avatar}>
                  <span class="sp-avatar" aria-hidden="true">
                    <Show when={hub()?.user?.avatar} fallback={initials(hub()?.user?.name ?? '')}>
                      <img src={hub()!.user!.avatar} alt="" />
                    </Show>
                  </span>
                </Show>
                {hub()?.user?.name ?? hub()!.principal}
              </span>
            </Show>
          </p>
        </div>

        <div class="sp-imm-omni" role="combobox" aria-expanded={results().length > 0 ? 'true' : 'false'}>
          <label class="sp-imm-omni__box">
            <Ic name="search" />
            <input
              ref={(el) => (omni = el)}
              value={query()}
              placeholder={conn() ? 'Go to, search, or paste a hub address' : 'Go to or search'}
              aria-label="Search"
              autocomplete="off"
              spellcheck={false}
              onInput={(e) => {
                setQuery(e.currentTarget.value);
                setSel(0);
              }}
              onKeyDown={onOmniKey}
            />
            <Show when={!onPhone()}>
              <Kbd>Ctrl K</Kbd>
            </Show>
          </label>
          <Show when={query().trim()}>
            <div class="sp-imm-omni__results" role="listbox">
              <Show when={results().length} fallback={<div class="sp-imm-omni__none">Nothing matches “{query().trim()}”.</div>}>
                <For each={results()}>
                  {(r, i) => (
                    <>
                      <Show when={i() === 0 || results()[i() - 1]!.group !== r.group}>
                        <div class="sp-imm-omni__group">{r.group}</div>
                      </Show>
                      <button
                        type="button"
                        role="option"
                        class="sp-imm-omni__item"
                        aria-selected={i() === sel() ? 'true' : 'false'}
                        onMouseMove={() => setSel(i())}
                        onClick={() => runResult(r)}
                      >
                        <Ic name={r.icon} />
                        <span class="sp-imm-omni__label">{r.label}</span>
                        <Show when={r.sub}>
                          <span class="sp-imm-omni__sub">{r.sub}</span>
                        </Show>
                      </button>
                    </>
                  )}
                </For>
              </Show>
            </div>
          </Show>
        </div>

        <Show when={!query().trim()}>
          <Show when={apps().length}>
            <section class="sp-imm-shelf">
              <h2>Apps</h2>
              <div class="sp-imm-tiles">
                <For each={apps()}>
                  {(p) => (
                    <button type="button" class="sp-imm-tile" data-nav onClick={() => goPlace(p.id)}>
                      <Mark icon={p.icon} label={p.label} />
                      <span class="sp-imm-tile__label">{p.label}</span>
                      <span class="sp-imm-tile__sub">
                        <Show when={p.count?.() !== undefined}>
                          {p.count!()} {p.count!() === 1 ? 'item' : 'items'}
                        </Show>
                      </span>
                    </button>
                  )}
                </For>
              </div>
            </section>
          </Show>

          <section class="sp-imm-shelf">
            <h2>Manage</h2>
            <div class="sp-imm-tiles sp-imm-tiles--small">
              <For each={manage()}>
                {(h) => (
                  <button type="button" class="sp-imm-tile sp-imm-tile--small" data-nav onClick={h.run}>
                    <Mark icon={h.icon} label={h.title} />
                    <span class="sp-imm-tile__label">{h.title}</span>
                    <span class="sp-imm-tile__sub">{h.sub}</span>
                  </button>
                )}
              </For>
            </div>
          </section>

          <Show when={conn()}>
            {(cn) => (
              <section class="sp-imm-shelf">
                <h2>Hubs</h2>
                <div class="sp-imm-chips">
                  <Show when={live().local}>
                    <button type="button" class="sp-imm-chip" data-nav aria-current={remote() ? undefined : 'true'} onClick={() => remote() && void cn().useLocal()}>
                      <span class={dotClass(remote() ? undefined : statusTone(status()))} />
                      This computer
                    </button>
                  </Show>
                  <For each={hubProfiles(cn().profiles)}>
                    {(p) => {
                      const current = () => remote() && p.id === cn().activeProfileId;
                      return (
                        <button type="button" class="sp-imm-chip" data-nav aria-current={current() ? 'true' : undefined} title={p.baseUrl} onClick={() => !current() && pickHub(p)}>
                          <span class={dotClass(current() ? statusTone(status()) : undefined)} />
                          {p.name}
                          <Show when={p.signedIn === false}>
                            <span class="sp-faint">signed out</span>
                          </Show>
                        </button>
                      );
                    }}
                  </For>
                  <button type="button" class="sp-imm-chip sp-imm-chip--add" data-nav onClick={() => openSignIn(ctx)}>
                    <Ic name="plus" />
                    Connect a hub
                  </button>
                </div>
              </section>
            )}
          </Show>

          <Show when={recent().length}>
            <section class="sp-imm-shelf">
              <h2>Recent</h2>
              <div class="sp-imm-chips">
                <For each={recent()}>
                  {(r) => (
                    <button
                      type="button"
                      class="sp-imm-chip"
                      data-nav
                      onClick={() => {
                        if (r.place.startsWith('hub:')) openHub(r.place.slice(4));
                        else if (!c.places.get(r.place)) root.overlays.toast({ title: `${r.label} is not available on this hub` });
                        else if (r.ref) {
                          // A thing made again has a new id: find it by its name when the old id is gone.
                          const recs = c.places.get(r.place)!.records?.() ?? [];
                          const now = recs.find((x) => x.ref.kind === r.ref!.kind && x.ref.id === r.ref!.id) ?? recs.find((x) => x.ref.kind === r.ref!.kind && x.label === r.label);
                          openRef(now?.ref ?? r.ref, r.place);
                        }
                        else goPlace(r.place);
                      }}
                    >
                      <Ic name={r.icon && ICONS[r.icon] ? r.icon : r.ref ? 'file' : 'apps'} />
                      {r.label}
                    </button>
                  )}
                </For>
              </div>
            </section>
          </Show>
        </Show>
        <Show when={!onPhone()}>
          <p class="sp-imm-foot">
            Press <Kbd>?</Kbd> for keys
          </p>
        </Show>
      </div>
    );
  }

  /** The tabs of a screen of Sparrow's and the places that extend it, when there is more than one. */
  function FamilyTabs(p: { of?: HubScreenId; current: string }): JSX.Element {
    const members = () => (p.of ? family(p.of) : []);
    return (
      <Show when={members().length > 1}>
        <div class="sp-tabs sp-imm-tabs" role="tablist">
          <For each={members()}>
            {(m) => (
              <button type="button" class="sp-tab" role="tab" data-nav aria-selected={m.id === p.current ? 'true' : 'false'} onClick={() => m.id !== p.current && openMember(m)}>
                {m.label}
              </button>
            )}
          </For>
        </div>
      </Show>
    );
  }

  /** A hub screen, drawn by the console's renderer into a wide sheet. */
  function HubSheet(p: { id: string }): JSX.Element {
    const s = () => props.screens().find((x) => x.id === p.id);
    let el!: HTMLDivElement;
    createEffect(
      () => dataTick(),
      () => {
        const sc = untrack(s);
        if (sc && el) void sc.render(el, ctx).catch((e) => (el.textContent = errText(e)));
      },
    );
    return (
      <div class="sp-imm-col sp-imm-col--wide">
        <div class="sp-imm-sheet">
          <div class="sp-imm-sheet__head">
            <Mark icon={s()?.icon} label={s()?.title ?? ''} />
            <h2>{s()?.title}</h2>
          </div>
          <FamilyTabs of={screenKey(p.id)} current={p.id} />
          <div class="sp-imm-surface" ref={el} />
        </div>
      </div>
    );
  }

  /** Menu items as quiet buttons: a record's or a place's actions. */
  function Acts(p: { items: MenuItem[]; cls?: string }): JSX.Element {
    return (
      <For each={p.items}>
        {(m) => (
          <button
            type="button"
            class={[p.cls ?? 'sp-imm-act', { [`${p.cls ?? 'sp-imm-act'}--danger`]: !!m.danger }]}
            data-nav
            disabled={m.disabled}
            onClick={(e) => {
              e.stopPropagation();
              m.run();
            }}
          >
            <Show when={m.icon && ICONS[m.icon]}>
              <Ic name={m.icon} />
            </Show>
            <span>{m.label}</span>
          </button>
        )}
      </For>
    );
  }

  /** A place: its actions, its records as rows, or its own view when it lists none. D shows the view instead. */
  function PlaceStage(): JSX.Element {
    const p = () => place();
    const actions = () => p()?.actions?.() ?? [];
    return (
      <div class={['sp-imm-col', { 'sp-imm-col--wide': !records().length || details() || !!p()?.extends }]}>
        <div class="sp-imm-place">
          <Mark icon={p()?.icon} label={p()?.label ?? ''} />
          <h2>{p()?.extends ? (props.screens().find((x) => screenKey(x.id) === p()?.extends)?.title ?? p()?.label) : p()?.label}</h2>
          <Show when={p()?.count?.() !== undefined}>
            <span class="sp-faint">{p()!.count!()}</span>
          </Show>
          <Show when={records().length && !details() && actions().length}>
            <div class="sp-imm-place__actions">
              <Acts items={actions()} cls="sp-imm-act" />
            </div>
          </Show>
        </div>
        <FamilyTabs of={p()?.extends} current={p()?.id ?? ''} />
        <Show when={records().length && !details()}>
          <div class="sp-imm-rows">
            <For each={records()}>{(r) => <RecordRow r={r} place={seg()!.place} />}</For>
          </div>
          <button type="button" class="sp-imm-more" data-nav onClick={() => setDetails(true)}>
            <Ic name="expand" />
            Everything in {p()?.label}
            <Kbd>D</Kbd>
          </button>
          <PlaceLayer seg={seg()} />
        </Show>
        <Show when={!records().length || details()}>
          <div class="sp-imm-sheet">
            <div class="sp-imm-surface">
              <SegmentView seg={seg()} />
            </div>
          </div>
        </Show>
      </div>
    );
  }

  function RecordRow(p: { r: PlaceRecord; place: string }): JSX.Element {
    return (
      <div class="sp-imm-row" ref={menuHost(() => p.r.menu ?? [])}>
        <button type="button" class="sp-imm-row__main" data-nav onClick={() => openRef(p.r.ref, p.place)}>
          <Mark icon={p.r.icon} label={p.r.label} tone={p.r.tone} />
          <span class="sp-imm-row__text">
            <b>{p.r.label}</b>
            <Show when={p.r.meta}>
              <span>{p.r.meta}</span>
            </Show>
          </span>
          <Show when={p.r.tone}>
            <span class={dotClass(p.r.tone)} />
          </Show>
        </button>
      </div>
    );
  }

  /** The actions menu at a point: kept on screen, keyboard driven, destructive actions last behind a line. */
  function ActionsMenu(p: { at: MenuAt }): JSX.Element {
    const [pos, setPos] = createSignal({ x: p.at.x, y: p.at.y });
    let pop!: HTMLDivElement;
    const entries = () => Array.from(pop.querySelectorAll<HTMLButtonElement>('.sp-imm-pop__item:not([disabled])'));
    const place = (el: HTMLDivElement) => {
      pop = el;
      setTimeout(() => {
        const r = el.getBoundingClientRect();
        const x = Math.max(8, Math.min(p.at.x, window.innerWidth - r.width - 8));
        const y = p.at.y + r.height > window.innerHeight - 8 ? Math.max(8, p.at.y - r.height) : p.at.y;
        setPos({ x, y });
        entries()[0]?.focus();
      }, 0);
    };
    const onKey = (e: KeyboardEvent) => {
      const list = entries();
      const at = list.indexOf(document.activeElement as HTMLButtonElement);
      if (e.key === 'Escape' || e.key === 'Tab' || e.key === 'ContextMenu') closeMenu(true);
      else if (e.key === 'ArrowDown') list[(at + 1) % list.length]?.focus();
      else if (e.key === 'ArrowUp') list[(at - 1 + list.length) % list.length]?.focus();
      else if (e.key === 'Home') list[0]?.focus();
      else if (e.key === 'End') list[list.length - 1]?.focus();
      else return;
      e.preventDefault();
      e.stopPropagation();
    };
    return (
      <div
        class="sp-imm-ctx"
        onPointerDown={(e) => e.target === e.currentTarget && closeMenu(false)}
        onContextMenu={(e) => {
          e.preventDefault();
          e.stopPropagation();
          closeMenu(false);
        }}
      >
        <div class="sp-imm-pop" role="menu" aria-label="Actions" ref={place} style={{ left: `${pos().x}px`, top: `${pos().y}px` }} onKeyDown={onKey}>
          <For each={p.at.items}>
            {(m, i) => (
              <>
                <Show when={m.danger && i() > 0 && !p.at.items[i() - 1]!.danger}>
                  <div class="sp-imm-pop__sep" role="separator" />
                </Show>
                <button
                  type="button"
                  role="menuitem"
                  class={['sp-imm-pop__item', { 'sp-imm-pop__item--danger': !!m.danger }]}
                  disabled={m.disabled}
                  onClick={() => {
                    closeMenu(true);
                    // Run once the menu is gone, so a dialog the action opens takes focus from where it was opened.
                    setTimeout(() => m.run(), 0);
                  }}
                >
                  <Ic name={m.icon && ICONS[m.icon] ? m.icon : 'command'} />
                  <span>{m.label}</span>
                </button>
              </>
            )}
          </For>
        </div>
      </div>
    );
  }

  /** A thing: its views as a rail of icon tiles, and the chosen view filling the rest with its actions at the head. */
  function Thing(): JSX.Element {
    const ref = () => seg()!.ref!;
    const view = () => views().find((x) => x.id === lens()) ?? views()[0];
    const target = () => ({ ...seg()!, view: view()?.id }).ref;
    const menu = () => record()?.menu ?? [];
    let rail!: HTMLDivElement;
    let endRail: HTMLDivElement | undefined;
    onCleanup(() => {
      if (endRail && root.railEnd.peek() === endRail) root.railEnd.set(undefined);
    });
    onSettled(() => {
      if (!rootEl.contains(document.activeElement) || document.activeElement === document.body) rail.querySelector<HTMLElement>('[aria-current="true"]')?.focus();
    });
    return (
      <div class="sp-imm-thing" ref={menuHost(menu)}>
        <div class="sp-imm-rail" ref={rail}>
          <For each={views()}>
            {(v, i) => (
              <button
                type="button"
                class="sp-imm-tab"
                data-nav
                aria-label={v.label}
                data-tip={i() < 9 ? `${v.label}  ${i() + 1}` : v.label}
                aria-current={v.id === view()?.id ? 'true' : undefined}
                onClick={() => setLens(v.id)}
                onFocus={(e) => e.currentTarget.matches(':focus-visible') && setLens(v.id)}
              >
                <Ic name={v.icon && ICONS[v.icon] ? v.icon : 'file'} />
              </button>
            )}
          </For>
        </div>
        <section class="sp-imm-view">
          <Show when={view()} keyed fallback={<div class="sp-imm-view__empty">Nothing more to show for this.</div>}>
            {(v) => (
              <div class={['sp-imm-view__col', { 'sp-imm-view__col--fill': !!v.fill }]}>
                <div class="sp-imm-view__body sp-imm-surface">
                  <Guarded component={v.render} props={{ target: target()! }} what={v.label} />
                </div>
              </div>
            )}
          </Show>
        </section>
        <div
          class="sp-imm-rail sp-imm-rail--end"
          ref={(el) => {
            endRail = el;
            root.railEnd.set(el);
          }}
        >
        </div>
      </div>
    );
  }
}
