import { createSignal } from 'solid-js';
export function cell(initial) {
    let value = initial;
    const [track, bump] = createSignal(0, { ownedWrite: true });
    return {
        get() {
            track();
            return value;
        },
        peek: () => value,
        set(v) {
            value = v;
            bump((n) => n + 1);
        },
    };
}
/** Wraps a cleanup so that calling it again does nothing. */
export function once(fn) {
    let done = false;
    return () => {
        if (done)
            return;
        done = true;
        fn();
    };
}
//# sourceMappingURL=cell.js.map