// @vitest-environment happy-dom
// The console as a Solid component (console.tsx), mounted by mountWorkspace: screens, places, hubs and the pill.
import { afterEach, describe, expect, it, vi } from 'vitest';
import { flush } from 'solid-js';
import { hubProfiles, mountSwitcher, mountWorkspace, root } from '../src/ui/hub-ui.js';
import { FAKE_CONTEXT, registerFakeHub } from '../src/ui/playground/fake-hub.js';

const cleanups: (() => void)[] = [];
afterEach(() => {
  cleanups.splice(0).forEach((c) => c());
  document.body.innerHTML = '';
});

const tick = async () => {
  flush();
  await new Promise((r) => setTimeout(r, 0));
  flush();
};
const row = (el: ParentNode, label: string) =>
  [...el.querySelectorAll<HTMLElement>('.sp-side__label')].find((s) => s.textContent?.trim() === label)?.closest('button') ?? undefined;
const title = (el: HTMLElement) => el.querySelector('.sp-main__head h1')?.textContent;

function mounted() {
  const el = document.createElement('div');
  document.body.append(el);
  const ws = mountWorkspace(el, FAKE_CONTEXT, { onImmersive: vi.fn() });
  cleanups.push(() => ws.dispose());
  return { el, ws };
}

describe('console', () => {
  it('lists the screens and the places, and opens them', async () => {
    registerFakeHub();
    const { el } = mounted();
    await tick();
    const side = el.querySelector('[data-part="nav-sidebar"]')!;
    expect(row(side, 'Overview')).toBeDefined();
    expect(row(side, 'Nodes & peers')).toBeDefined();
    row(side, 'Nodes & peers')!.click();
    await tick();
    expect(title(el)).toBe('Nodes & peers');
    expect(row(side, 'Nodes & peers')!.getAttribute('aria-current')).toBe('page');
    const place = root.contributions.places.list().find((p) => !p.extends && p.section !== 'manage')!;
    row(side, place.label)!.click();
    await tick();
    expect(title(el)).toBe(place.label);
    expect(el.querySelector('.sp-area')).not.toBeNull();
    expect(row(side, 'Nodes & peers')!.getAttribute('aria-current')).toBeNull();
  });

  it('draws the trail, the lenses and the history in its head, and no bar of its own over a place', async () => {
    registerFakeHub();
    const { el } = mounted();
    await tick();
    const side = el.querySelector('[data-part="nav-sidebar"]')!;
    const head = el.querySelector('.sp-main__head')!;
    const crumbs = () => Array.from(head.querySelectorAll('.sp-trail__crumb')).map((c) => c.textContent?.trim());
    const lens = () => Array.from(head.querySelectorAll('.sp-lens')).map((l) => [l.textContent?.trim(), l.hasAttribute('data-checked')]);
    row(side, 'Machines')!.click();
    await tick();
    expect(crumbs()).toEqual(['Machines']);
    // The place's view draws no back button, trail or commands menu of its own.
    expect(el.querySelector('.sp-area .sp-trail, .sp-area [aria-label="Back"], .sp-area [aria-label="Commands"]')).toBeNull();
    expect(lens()).toEqual([]);

    // People's root has three views, drawn as lenses; Ctrl+2 puts the second on, and it is remembered.
    row(side, 'People')!.click();
    await tick();
    expect(lens()).toEqual([['People', true], ['Groups', false], ['Grants', false]]);
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '2', ctrlKey: true, cancelable: true }));
    await tick();
    expect(lens()).toEqual([['People', false], ['Groups', true], ['Grants', false]]);
    expect(crumbs()).toEqual(['PeopleGroups']);
    expect(title(el)).toBe('People: Groups');

    // A group drills in under the lens: the trail grows, back returns to Groups, forward to the group.
    root.nav.open({ kind: 'group', id: 'ops', label: 'Operations' });
    await tick();
    expect(crumbs()).toEqual(['PeopleGroups', 'Operations']);
    expect(head.querySelector('[data-part="stepper"]')?.textContent).toContain('1 of 3');
    expect(el.querySelectorAll('.sp-area__tabs [role="tab"]').length).toBe(2);
    (head.querySelector('[aria-label="Back"]') as HTMLButtonElement).click();
    await tick();
    expect(crumbs()).toEqual(['PeopleGroups']);
    (head.querySelector('[aria-label="Forward"]') as HTMLButtonElement).click();
    await tick();
    expect(crumbs()).toEqual(['PeopleGroups', 'Operations']);

    // Leaving and coming back opens the view last chosen.
    row(side, 'Machines')!.click();
    await tick();
    row(side, 'People')!.click();
    await tick();
    expect(lens()).toEqual([['People', false], ['Groups', true], ['Grants', false]]);
    root.nav.setLens('people.people');
    await tick();
  });

  it('shows the hub, its status and the saved hubs', async () => {
    const { el } = mounted();
    await tick();
    expect(el.querySelector('.sp-hub__name')?.textContent).toBe('Playground');
    expect(el.querySelector('.sp-hub__sub')?.textContent).toContain('Ada Lovelace');
    expect(el.querySelector('.sp-hub .sp-dot--live')).not.toBeNull();
    const hubs = el.querySelector('nav[aria-label="Hubs"]')!;
    expect(hubs.textContent).toContain('cloud');
    expect(hubs.querySelectorAll('[aria-label^="Forget"]').length).toBe(hubProfiles(FAKE_CONTEXT.connections!.profiles).length);
  });

  it('opens the palette with Ctrl+K and goes where it is told', async () => {
    registerFakeHub();
    const { el } = mounted();
    await tick();
    window.dispatchEvent(new KeyboardEvent('keydown', { key: 'k', ctrlKey: true, cancelable: true }));
    await tick();
    const input = document.querySelector<HTMLInputElement>('.sp-palette__input')!;
    expect(input).not.toBeNull();
    input.value = 'nodes';
    input.dispatchEvent(new Event('input', { bubbles: true }));
    await tick();
    (document.querySelector('.sp-palette__item') as HTMLElement).click();
    await tick();
    expect(title(el)).toBe('Nodes & peers');
    expect(document.querySelector('.sp-palette__input')).toBeNull();
  });

  it('shows the pill, and Sparrow over the app with Ctrl+.', async () => {
    const stop = mountSwitcher(FAKE_CONTEXT, { name: 'Notes' });
    cleanups.push(stop);
    await tick();
    const pill = document.querySelector<HTMLButtonElement>('.sp-fab')!;
    expect(pill.textContent).toContain('Sparrow');
    pill.click();
    await tick();
    expect(pill.hidden).toBe(true);
    expect(document.querySelector('.sp-tabout .sp-imm')).not.toBeNull();
    window.dispatchEvent(new KeyboardEvent('keydown', { key: '.', ctrlKey: true }));
    await tick();
    expect(pill.hidden).toBe(false);
  });
});
