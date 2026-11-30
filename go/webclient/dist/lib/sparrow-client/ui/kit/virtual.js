/// <reference lib="dom" />
// The rows of a long list that are in view, for a list that draws only those (a big table, a long log). Rows are
// taken to be the same height: the first one drawn is measured, and `size` is the guess until then.
import { createMemo, createSignal, onCleanup } from 'solid-js';
export function windowed(count, opts = {}) {
    const [top, setTop] = createSignal(0);
    const [height, setHeight] = createSignal(600);
    const [size, setSize] = createSignal(opts.size ?? 36);
    const over = opts.overscan ?? 8;
    let el;
    let ro;
    onCleanup(() => ro?.disconnect());
    const range = createMemo(() => {
        const n = count();
        if (opts.on && !opts.on())
            return { start: 0, end: n, before: 0, after: 0 };
        const s = size();
        const start = Math.max(0, Math.min(n, Math.floor(top() / s) - over));
        const end = Math.max(start, Math.min(n, Math.ceil((top() + height()) / s) + over));
        return { start, end, before: start * s, after: (n - end) * s };
    });
    return {
        range,
        attach(e) {
            el = e;
            if (e.clientHeight)
                setHeight(e.clientHeight);
            ro?.disconnect();
            if (typeof ResizeObserver !== 'undefined') {
                ro = new ResizeObserver(() => {
                    if (e.clientHeight)
                        setHeight(e.clientHeight);
                });
                ro.observe(e);
            }
        },
        measure(row) {
            const h = row?.getBoundingClientRect().height;
            if (h && Math.abs(h - size()) > 0.5)
                setSize(h);
        },
        onScroll() {
            if (el)
                setTop(el.scrollTop);
        },
    };
}
//# sourceMappingURL=virtual.js.map