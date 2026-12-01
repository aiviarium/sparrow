/// <reference lib="dom" />
// What the command palette lists, for both renderers: places, records, Sparrow's screens and saved hubs as results;
// the modules' commands and Sparrow's own as actions; the lenses of what is open. Each renderer says how to go.

import { errText } from './common.js';
import { appearance } from './kit/appearance.js';
import type { Ref } from './kit/nav.js';
import { root } from './kit/root.js';
import type { PaletteCommand, PaletteSection } from './kit/types.js';
import { openSignIn } from './sign-in.js';
import type { HubScreen } from './immersive.js';
import type { HubContext, SavedHub } from './hub-ui.js';
import { hubProfiles } from './hub-ui.js';

const nav = root.nav;
const c = root.contributions;

export interface PaletteHooks {
  ctx: HubContext;
  screens: () => HubScreen[];
  openScreen: (id: string) => void;
  openPlace: (id: string) => void;
  openRecord: (ref: Ref, place: string) => void;
  /** The other renderer, as an action. */
  swap?: { label: string; icon: string; run: () => void };
  onRefresh?: () => void;
}

/** Switches to a saved hub, through the sign-in flow when it was saved without one. */
export function pickHub(ctx: HubContext, h: SavedHub): void {
  if (h.signedIn === false && h.baseUrl) openSignIn(ctx, { hub: { url: h.baseUrl, name: h.name } });
  else void ctx.connections?.selectProfile(h.id).catch((e) => root.overlays.toast({ title: `Could not switch to ${h.name}`, description: errText(e), tone: 'danger' }));
}

const looksLikeHub = (s: string) => /^(sparrow:\/\/|https?:\/\/)/i.test(s) || /^[\w.-]+\.[a-z]{2,}(:\d+)?(\/.*)?$/i.test(s) || /^[\w.-]+:\d+$/.test(s);

/** The results for what is typed. Records and hubs show only once something is typed. */
export function paletteSearch(h: PaletteHooks): (q: string) => PaletteSection[] {
  return (q) => {
    const out: PaletteSection[] = [];
    if (q && looksLikeHub(q) && h.ctx.connections) {
      // Matched by its own words, so the ranking keeps it whatever the address is.
      out.push({
        title: 'Connect',
        commands: [
          {
            id: 'connect',
            label: `Connect to ${q}`,
            keywords: q.toLowerCase().split(/\s+/),
            icon: 'link',
            run: () => openSignIn(h.ctx, q.startsWith('sparrow://') ? { link: q } : { hub: { url: /^https?:/.test(q) ? q : `https://${q}` } }),
          },
        ],
      });
    }
    out.push(
      { title: 'Places', commands: c.places.list().map((p) => ({ id: `p:${p.id}`, label: p.label, icon: p.icon, hint: p.group, run: () => h.openPlace(p.id) })) },
      { title: 'Hub', commands: h.screens().map((s) => ({ id: `h:${s.id}`, label: s.title, icon: s.icon, hint: s.sub, run: () => h.openScreen(s.id) })) },
    );
    if (q) {
      for (const p of c.places.list()) {
        const recs = p.records?.() ?? [];
        if (recs.length) {
          out.push({
            title: p.label,
            commands: recs.map((r) => ({ id: `r:${p.id}:${r.ref.kind}:${r.ref.id}`, label: r.label, hint: r.meta, icon: r.icon ?? p.icon, run: () => h.openRecord(r.ref, p.id) })),
          });
        }
      }
      const hubs = hubProfiles(h.ctx.connections?.profiles);
      if (hubs.length) out.push({ title: 'Hubs', commands: hubs.map((x) => ({ id: `hub:${x.id}`, label: x.name, hint: x.baseUrl, icon: 'globe', run: () => pickHub(h.ctx, x) })) });
    }
    return out;
  };
}

/** What `>` lists: the modules' commands, then Sparrow's. */
export function paletteActions(h: PaletteHooks): PaletteSection[] {
  return [
    {
      title: 'Commands',
      commands: c.commands
        .list()
        .filter((x) => x.when?.() !== false)
        .map((x) => ({ id: `c:${x.id}`, label: x.label, icon: x.icon ?? 'command', shortcut: x.shortcut, hint: x.group, run: () => x.run() })),
    },
    {
      title: 'Sparrow',
      commands: [
        ...(h.swap ? [{ id: 's:swap', label: h.swap.label, icon: h.swap.icon, shortcut: 'mod+b', run: h.swap.run }] : []),
        ...(h.ctx.connections ? [{ id: 's:hub', label: 'Switch hub', icon: 'globe', shortcut: 'mod+shift+k', run: () => openSignIn(h.ctx) }] : []),
        { id: 's:theme', label: 'Switch theme', icon: 'sun', keywords: ['dark', 'light'], run: () => appearance().toggleTheme() },
        ...(h.onRefresh ? [{ id: 's:refresh', label: 'Refresh', icon: 'refresh', run: h.onRefresh }] : []),
      ],
    },
  ];
}

/** What `:` lists: the lenses of what is open. */
export function paletteLenses(): PaletteCommand[] {
  return nav
    .lenses()
    .filter((l) => !l.hidden || l.current)
    .map((l) => ({ id: `l:${l.id}`, label: l.label, icon: l.icon, hint: l.current ? 'On' : undefined, shortcut: l.key ? `mod+${l.key}` : undefined, run: () => l.put() }));
}
