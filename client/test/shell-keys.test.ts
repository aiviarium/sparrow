// @vitest-environment happy-dom
// The shells' keys next to text fields and editors (spec/ui.md 5.14): a field keeps the keys it uses, a handler that
// took a key keeps it, and Ctrl+Shift+P opens the palette from anywhere.
import { afterEach, describe, expect, it } from 'vitest';
import { flush } from 'solid-js';
import { forcePhone, mountShell } from '../src/ui/hub-ui.js';
import { FAKE_CONTEXT, registerFakeHub } from '../src/ui/playground/fake-hub.js';

const cleanups: (() => void)[] = [];
afterEach(() => {
  cleanups.splice(0).forEach((c) => c());
  forcePhone(null);
  document.body.innerHTML = '';
});
const tick = async () => {
  flush();
  await new Promise((r) => setTimeout(r, 0));
  flush();
};

async function shell(mode: 'console' | 'immersive'): Promise<HTMLElement> {
  registerFakeHub();
  forcePhone(false);
  const el = document.createElement('div');
  document.body.append(el);
  const s = mountShell(el, FAKE_CONTEXT, { mode });
  cleanups.push(() => s.dispose());
  await tick();
  return el;
}

/** A contenteditable editor and a text input inside the shell, the way a module's view would draw them. */
function fields(host: Element) {
  const editor = document.createElement('div');
  editor.contentEditable = 'true';
  editor.tabIndex = 0;
  const input = document.createElement('input');
  host.append(editor, input);
  return { editor, input };
}

/** Sends a key from an element, focused first, and returns the event. */
function press(el: HTMLElement, init: KeyboardEventInit): KeyboardEvent {
  el.focus();
  const ev = new KeyboardEvent('keydown', { bubbles: true, cancelable: true, ...init });
  el.dispatchEvent(ev);
  return ev;
}

const palette = () => document.querySelector('.sp-palette__input');

describe('console keys', () => {
  it('leaves Ctrl+K and Ctrl+Shift+K in an editor or a text field to it', async () => {
    const el = await shell('console');
    const { editor, input } = fields(el.querySelector('.sp-main__inner')!);
    for (const target of [editor, input]) {
      expect(press(target, { key: 'k', ctrlKey: true }).defaultPrevented).toBe(false);
      expect(press(target, { key: 'K', ctrlKey: true, shiftKey: true }).defaultPrevented).toBe(false);
      await tick();
      expect(palette()).toBeNull();
      expect(document.querySelector('[role="dialog"]')).toBeNull();
    }
  });

  it('opens the palette with Ctrl+Shift+P, in a field too', async () => {
    const el = await shell('console');
    const { editor } = fields(el.querySelector('.sp-main__inner')!);
    expect(press(editor, { key: 'P', metaKey: true, shiftKey: true }).defaultPrevented).toBe(true);
    await tick();
    expect(palette()).not.toBeNull();
  });

  it('leaves a key that an editor took with preventDefault', async () => {
    const el = await shell('console');
    const { editor } = fields(el.querySelector('.sp-main__inner')!);
    editor.contentEditable = 'false';
    editor.addEventListener('keydown', (e) => e.preventDefault());
    press(editor, { key: 'k', ctrlKey: true });
    press(editor, { key: 'P', ctrlKey: true, shiftKey: true });
    await tick();
    expect(palette()).toBeNull();
  });

  it('opens the palette from its Search button and from Ctrl+K outside fields', async () => {
    const el = await shell('console');
    el.querySelector<HTMLButtonElement>('.sp-main__end [aria-label="Search"]')!.click();
    await tick();
    expect(palette()).not.toBeNull();
    (palette() as HTMLElement).dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true, cancelable: true }));
    await tick();
    expect(press(document.body, { key: 'k', ctrlKey: true }).defaultPrevented).toBe(true);
    await tick();
    expect(palette()).not.toBeNull();
  });

  it('leaves Ctrl+B in an editor to it, and swaps to immersive outside one', async () => {
    const el = await shell('console');
    const { editor } = fields(el.querySelector('.sp-main__inner')!);
    expect(press(editor, { key: 'b', ctrlKey: true }).defaultPrevented).toBe(false);
    await tick();
    expect(el.querySelector('.sp-imm')).toBeNull();
    editor.blur();
    expect(press(document.body, { key: 'b', ctrlKey: true }).defaultPrevented).toBe(true);
    await tick();
    await tick();
    expect(el.querySelector('.sp-imm')).not.toBeNull();
  });
});

describe('immersive keys', () => {
  it('leaves Ctrl+B and Ctrl+K in an editor to it', async () => {
    const el = await shell('immersive');
    const { editor } = fields(el.querySelector('.sp-imm')!);
    expect(press(editor, { key: 'b', ctrlKey: true }).defaultPrevented).toBe(false);
    expect(press(editor, { key: 'k', ctrlKey: true }).defaultPrevented).toBe(false);
    await tick();
    expect(el.querySelector('.sp-imm')).not.toBeNull();
    expect(document.activeElement).toBe(editor);
  });

  it('opens the palette with Ctrl+Shift+P, in a field too', async () => {
    const el = await shell('immersive');
    const { input } = fields(el.querySelector('.sp-imm')!);
    expect(press(input, { key: 'P', ctrlKey: true, shiftKey: true }).defaultPrevented).toBe(true);
    await tick();
    expect(palette()).not.toBeNull();
  });
});
