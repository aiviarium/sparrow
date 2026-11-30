/// <reference lib="dom" />
// The rows of a long list that are in view, for a list that draws only those (a big table, a long log). Rows are
// taken to be the same height: the first one drawn is measured, and `size` is the guess until then.

import { createMemo, createSignal, onCleanup } from 'solid-js';

export interface Window {
  /** The first row to draw and the one after the last. */
  start: number;
  end: number;
  /** The space above and below the drawn rows, in pixels. */
  before: number;
  after: number;
}

export interface Windowed {
  range: () => Window;
  /** Give it the scrolling element. */
  attach: (el: HTMLElement) => void;
  /** Give it a drawn row, so its height becomes the row size. */
  measure: (row: Element | undefined) => void;
  onScroll: () => void;
}

export function windowed(count: () => number, opts: { size?: number; overscan?: number; on?: () => boolean } = {}): Windowed {
  const [top, setTop] = createSignal(0);
  const [height, setHeight] = createSignal(600);
  const [size, setSize] = createSignal(opts.size ?? 36);
  const over = opts.overscan ?? 8;
  let el: HTMLElement | undefined;
  let ro: ResizeObserver | undefined;
  onCleanup(() => ro?.disconnect());
  const range = createMemo<Window>(() => {
    const n = count();
    if (opts.on && !opts.on()) return { start: 0, end: n, before: 0, after: 0 };
    const s = size();
    const start = Math.max(0, Math.min(n, Math.floor(top() / s) - over));
    const end = Math.max(start, Math.min(n, Math.ceil((top() + height()) / s) + over));
    return { start, end, before: start * s, after: (n - end) * s };
  });
  return {
    range,
    attach(e) {
      el = e;
      if (e.clientHeight) setHeight(e.clientHeight);
      ro?.disconnect();
      if (typeof ResizeObserver !== 'undefined') {
        ro = new ResizeObserver(() => {
          if (e.clientHeight) setHeight(e.clientHeight);
        });
        ro.observe(e);
      }
    },
    measure(row) {
      const h = row?.getBoundingClientRect().height;
      if (h && Math.abs(h - size()) > 0.5) setSize(h);
    },
    onScroll() {
      if (el) setTop(el.scrollTop);
    },
  };
}
