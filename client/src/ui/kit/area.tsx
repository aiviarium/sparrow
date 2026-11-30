/// <reference lib="dom" />
// The fallback's way of showing navigation (spec/ui.md 5): a breadcrumb from the stack, a tab per view when a
// thing has several, the side segment and an open panel next to it, and status items under it.

import { Errored, For, Show, createMemo, type Component } from 'solid-js';
import { Dynamic, Portal, render, type JSX } from '@solidjs/web';
import { Callout, Empty, Icon, IconButton, Menu, Outlet } from './kit.js';
import type { Ref, ResolvedView, Segment } from './nav.js';
import { root } from './root.js';

const nav = root.nav;
const c = root.contributions;

function labelOf(seg: Segment): string {
  if (!seg.ref) return c.places.get(seg.place)?.label ?? seg.place;
  return seg.ref.label ?? seg.ref.id;
}

/** Draws something a module registered, so that its failure stays inside its own box. */
export function Guarded<P extends Record<string, any>>(props: { component: Component<P>; props: P; what: string }): JSX.Element {
  return (
    <Errored
      fallback={(err, reset) => (
        <Callout tone="danger" title={`${props.what} failed`} actions={<IconButton icon="refresh" label="Try again" size="sm" onClick={reset} />}>
          {String(err() instanceof Error ? (err() as Error).message : err())}
        </Callout>
      )}
    >
      <Dynamic component={props.component} {...props.props} />
    </Errored>
  );
}

export function SegmentView(props: { seg: Segment | undefined }): JSX.Element {
  // The view and its target change together: a view is remounted for a new target instead of seeing it change, so
  // a record's view never runs against another place's segment (or none) while the area switches.
  let last: { key: string; view: ResolvedView; target: Ref | undefined } | undefined;
  const shown = createMemo(() => {
    const view = nav.viewFor(props.seg);
    if (!view) return undefined;
    const target = props.seg?.ref;
    const key = `${view.id}\u0000${target ? `${target.kind}\u0000${target.id}` : ''}`;
    if (last?.key !== key || last.view !== view) last = { key, view, target };
    return last;
  });
  return (
    <>
      <Show when={shown()} keyed fallback={<Empty icon="file" title="Nothing can show this">No view is registered for it.</Empty>}>
        {(s) => <Guarded component={s.view.render} props={{ target: s.target }} what={s.view.label} />}
      </Show>
      <PlaceLayer seg={props.seg} />
    </>
  );
}

/** A place's layer (Place.layer) while one of its segments without a ref is shown. */
export function PlaceLayer(props: { seg: Segment | undefined }): JSX.Element {
  const layer = createMemo(() => (props.seg && !props.seg.ref ? c.places.get(props.seg.place)?.layer : undefined));
  return (
    <Show when={layer()} keyed>
      {(l) => <Guarded component={l} props={{}} what="the place's dialogs" />}
    </Show>
  );
}

/** The current place: its trail, its views and the side segment. Draws nothing until a place is open. */
export function PlaceArea(): JSX.Element {
  const cur = () => nav.current();
  const views = createMemo(() => nav.viewsFor(cur()));
  const active = createMemo(() => nav.viewFor(cur())?.id);
  const commands = createMemo(() =>
    c.commands
      .list()
      .filter((x) => x.when?.() !== false)
      .map((x) => ({ label: x.label, icon: x.icon, run: () => x.run() })),
  );
  const panel = createMemo(() => {
    const id = nav.panel();
    return id ? c.panels.get(id) : undefined;
  });
  const status = () => c.status.list();
  return (
    <div class="sp-area">
      <div class="sp-area__bar">
        {/* Always there, so the trail does not move when there is history to go back to. */}
        <IconButton icon="back" label="Back" size="sm" disabled={!nav.canBack()} onClick={() => nav.back()} />
        <nav class="sp-trail" aria-label="Location">
          <For each={nav.location().stack}>
            {(seg, i) => (
              <>
                <Show when={i() > 0}>
                  <Icon name="chevron-right" size="sm" />
                </Show>
                <Show when={i() < nav.location().stack.length - 1} fallback={<span class="sp-trail__here" aria-current="page">{labelOf(seg)}</span>}>
                  <button type="button" class="sp-trail__step" onClick={() => nav.upTo(i())}>
                    {labelOf(seg)}
                  </button>
                </Show>
              </>
            )}
          </For>
        </nav>
        <Show when={views().length > 1}>
          <div class="sp-tabs" role="tablist">
            <For each={views()}>
              {(v) => (
                <button type="button" class="sp-tab" role="tab" aria-selected={v.id === active() ? 'true' : 'false'} onClick={() => nav.setView(v.id)}>
                  <Show when={v.icon}>{(n) => <Icon name={n()} size="sm" />}</Show>
                  {v.label}
                </button>
              )}
            </For>
          </div>
        </Show>
        <Show when={commands().length > 0}>
          <div class="sp-area__end">
            <Menu items={commands()} label="Commands" />
          </div>
        </Show>
      </div>
      <div class="sp-area__row">
        <div class="sp-area__main">
          <Show when={cur()} fallback={<Empty title="Nothing is open">Pick a place to start.</Empty>}>
            <SegmentView seg={cur()} />
          </Show>
        </div>
        <Show when={nav.side()}>
          {(side) => (
            <aside class="sp-area__side" aria-label={labelOf(side())}>
              <div class="sp-area__side-head">
                <span class="sp-area__side-title">{labelOf(side())}</span>
                <IconButton icon="x" label="Close" size="sm" onClick={() => nav.closeSide()} />
              </div>
              <SegmentView seg={side()} />
            </aside>
          )}
        </Show>
        <Show when={panel()?.side !== 'bottom' ? panel() : undefined}>
          {(p) => (
            <aside class="sp-area__side" aria-label={p().label}>
              <div class="sp-area__side-head">
                <span class="sp-area__side-title">{p().label}</span>
                <IconButton icon="x" label="Close" size="sm" onClick={() => nav.closePanel()} />
              </div>
              <Guarded component={p().render} props={{}} what={p().label} />
            </aside>
          )}
        </Show>
      </div>
      <Show when={panel()?.side === 'bottom' ? panel() : undefined}>
        {(p) => (
          <section class="sp-area__bottom" aria-label={p().label}>
            <div class="sp-area__side-head">
              <span class="sp-area__side-title">{p().label}</span>
              <IconButton icon="x" label="Close" size="sm" onClick={() => nav.closePanel()} />
            </div>
            <Guarded component={p().render} props={{}} what={p().label} />
          </section>
        )}
      </Show>
      <Show when={status().length > 0}>
        <footer class="sp-area__status">
          <For each={status().filter((s) => s.align !== 'end')}>{(s) => <Dynamic component={s.render} />}</For>
          <span class="sp-area__spacer" />
          <For each={status().filter((s) => s.align === 'end')}>{(s) => <Dynamic component={s.render} />}</For>
        </footer>
      </Show>
    </div>
  );
}

/** A nav list of the registered places, for a shell that has a sidebar but nothing of its own to put in it. */
export function PlaceList(props: { onPick?: (id: string) => void; active?: () => boolean }): JSX.Element {
  const here = (id: string) => (props.active?.() ?? true) && nav.current()?.place === id;
  return (
    <For each={c.places.list()}>
      {(p) => (
        <>
          <button
            type="button"
            class="sp-nav__item"
            aria-current={here(p.id) ? 'page' : undefined}
            onClick={() => {
              nav.go(p.id);
              props.onPick?.(p.id);
            }}
          >
            <Show when={p.icon}>{(n) => <Icon name={n()} />}</Show>
            <span class="sp-nav__text">{p.label}</span>
            <Show when={p.count?.()}>{(n) => <span class="sp-nav__meta">{n()}</span>}</Show>
          </button>
          <Show when={here(p.id) && p.records?.().length}>
            <div class="sp-nav__records">
              <For each={p.records!()}>
                {(r) => (
                  <button type="button" class="sp-nav__item sp-nav__item--record" onClick={() => nav.open(r.ref, { place: p.id })}>
                    <span class="sp-nav__text">{r.label}</span>
                    <Show when={r.meta}>
                      <span class="sp-nav__meta">{r.meta}</span>
                    </Show>
                  </button>
                )}
              </For>
            </div>
          </Show>
        </>
      )}
    </For>
  );
}

/** Mounts a Solid tree inside .sp-ui; returns the unmount. */
export function mount(el: HTMLElement, view: () => JSX.Element): () => void {
  el.classList.add('sp-ui');
  return render(view, el);
}

/** Mounts the overlay outlet (toasts, confirm and prompt) at the end of the body, once per page. */
let outletDispose: (() => void) | undefined;
export function ensureOutlet(doc: Document = document): () => void {
  if (outletDispose) return outletDispose;
  const host = doc.createElement('div');
  host.dataset.sparrowOutlet = '';
  doc.body.appendChild(host);
  const dispose = mount(host, () => <Outlet />);
  outletDispose = () => {
    dispose();
    host.remove();
    outletDispose = undefined;
  };
  return outletDispose;
}


/**
 * A view's own controls, as tiles on the immersive renderer's rail at the end of the stage, beside the thing's
 * actions. Draws nothing where there is no such rail (the console): a view gives the console its controls itself.
 */
export function ViewRail(props: { children?: JSX.Element }): JSX.Element {
  return (
    <Show when={root.railEnd.get()} keyed>
      {(el) => <Portal mount={el}>{props.children}</Portal>}
    </Show>
  );
}

/** An icon tile on a rail: the label names it on hover and focus, and to screen readers. */
export function RailButton(props: { icon: string; label: string; onClick?: () => void; disabled?: boolean; danger?: boolean; pressed?: boolean }): JSX.Element {
  return (
    <button
      type="button"
      class={['sp-imm-tab', { 'sp-imm-tab--danger': !!props.danger }]}
      data-nav
      aria-label={props.label}
      data-tip={props.label}
      aria-pressed={props.pressed === undefined ? undefined : props.pressed ? 'true' : 'false'}
      disabled={props.disabled}
      onClick={() => props.onClick?.()}
    >
      <Icon name={props.icon} />
    </button>
  );
}
