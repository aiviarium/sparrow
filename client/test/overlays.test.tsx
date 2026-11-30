// @vitest-environment happy-dom
// The overlays (kit/overlays.tsx): what opens them, what they hold, and what closing them hands back.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { createComponent, createSignal, flush, type Component } from 'solid-js';
import { render, type JSX } from '@solidjs/web';
import { ContextMenu, Popover, PointMenu, Sheet, ordered, type MenuItem } from '../src/ui/kit/index.js';

const cleanups: (() => void)[] = [];
afterEach(() => cleanups.splice(0).forEach((c) => c()));

function mount(view: () => JSX.Element): HTMLElement {
  const el = document.createElement('div');
  el.className = 'sp-ui';
  document.body.appendChild(el);
  const dispose = render(view, el);
  cleanups.push(() => {
    dispose();
    el.remove();
  });
  flush();
  return el;
}

const tick = async () => {
  flush();
  await new Promise((r) => setTimeout(r, 0));
  flush();
};

const items = (run: (label: string) => void): MenuItem[] => [
  { label: 'Delete', icon: 'trash', danger: true, run: () => run('Delete') },
  { label: 'Open', run: () => run('Open') },
  { label: 'Rename', run: () => run('Rename') },
];

describe('overlays', () => {
  it('puts destructive actions last', () => {
    expect(ordered(items(() => {})).map((m) => m.label)).toEqual(['Open', 'Rename', 'Delete']);
  });

  it('opens a popover from its trigger and names it by its title', async () => {
    const el = mount(() =>
      createComponent(Popover as Component<any>, {
        title: 'Filter',
        trigger: (t: Record<string, unknown>) => <button {...t} type="button">Filter</button>,
        children: <p>Only mine</p>,
      }),
    );
    const trigger = el.querySelector('button')!;
    expect(trigger.getAttribute('aria-expanded')).toBe('false');
    trigger.click();
    await tick();
    expect(trigger.getAttribute('aria-expanded')).toBe('true');
    const pop = document.querySelector('[data-part="popover"]')!;
    expect(pop.textContent).toContain('Only mine');
    const by = pop.getAttribute('aria-labelledby');
    expect(by && document.getElementById(by)?.textContent).toBe('Filter');
  });

  it('opens a context menu on right-click, in order, and runs the chosen action', async () => {
    const ran = vi.fn();
    const el = mount(() => createComponent(ContextMenu as Component<any>, { items: items(ran), label: 'Machine actions', children: <div>build-01</div> }));
    const area = el.querySelector('[data-part="context-menu"]')!;
    area.dispatchEvent(new MouseEvent('contextmenu', { bubbles: true, cancelable: true, clientX: 40, clientY: 40 }));
    await tick();
    const menu = document.querySelector('[role="menu"][aria-label="Machine actions"]')!;
    expect(menu).not.toBeNull();
    const entries = Array.from(menu.querySelectorAll('[role="menuitem"]'));
    expect(entries.map((e) => e.textContent)).toEqual(['Open', 'Rename', 'Delete']);
    expect(menu.querySelector('[role="separator"]')).not.toBeNull();
    (entries[1] as HTMLElement).click();
    await tick();
    expect(ran).toHaveBeenCalledWith('Rename');
  });

  it('opens a point menu from code and reports when it closes', async () => {
    const [at, setAt] = createSignal<{ x: number; y: number; items: MenuItem[] }>();
    const closed = vi.fn(() => setAt(undefined));
    const ran = vi.fn();
    mount(() => <PointMenu at={at()} onClose={closed} />);
    expect(document.querySelector('[role="menu"]')).toBeNull();
    setAt({ x: 10, y: 10, items: items(ran) });
    await tick();
    const entry = Array.from(document.querySelectorAll('[role="menuitem"]')).find((e) => e.textContent === 'Open') as HTMLElement;
    entry.click();
    await tick();
    expect(ran).toHaveBeenCalledWith('Open');
    expect(closed).toHaveBeenCalled();
  });

  it('shows a sheet while open, with its title, and closes from its button', async () => {
    const [open, setOpen] = createSignal(true);
    const onClose = vi.fn(() => setOpen(false));
    mount(() => createComponent(Sheet as Component<any>, {
      get open() { return open(); },
      onClose,
      title: 'Logs',
      snapPoints: [0.5, 1],
      children: <pre>step 1 ok</pre>,
    }));
    await tick();
    const sheet = document.querySelector('[data-part="sheet"]')!;
    expect(sheet.getAttribute('role')).toBe('dialog');
    const by = sheet.getAttribute('aria-labelledby');
    expect(by && document.getElementById(by)?.textContent).toBe('Logs');
    expect(sheet.querySelector('.sp-sheet__handle')).not.toBeNull();
    sheet.querySelector<HTMLButtonElement>('button[aria-label="Close"]')!.click();
    await tick();
    expect(onClose).toHaveBeenCalled();
  });
});
