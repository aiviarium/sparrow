// Named parts with layered defaults and overrides (spec/ui.md section 2).
import { dynamic } from '@solidjs/web';
import { cell, once } from './cell.js';
/** `<namespace>.<local>@<major>`, both in the facet name grammar (spec/ui.md 2.1). */
export const PART_NAME = /^[a-z0-9-]+(\.[a-z0-9-]+)+@[1-9][0-9]*$/;
const RANK = { default: 0, module: 1, shell: 2 };
const Nothing = () => undefined;
export class PartRegistry {
    slots = new Map();
    wrapped = new WeakMap();
    seq = 0;
    /** Adds a layer and returns the function that removes it. */
    add(name, rank, owner, impl) {
        if (!PART_NAME.test(name))
            throw new Error(`"${name}" is not a part name (namespace.local@major)`);
        const slot = this.slot(name);
        const layer = { name, rank, owner, seq: ++this.seq, impl };
        slot.layers.set([...peek(slot), layer].sort((a, b) => RANK[b.rank] - RANK[a.rank] || b.seq - a.seq));
        return once(() => slot.layers.set(peek(slot).filter((l) => l !== layer)));
    }
    /** The part's component: draws the top layer, live, and nothing while there is none. */
    component(name) {
        if (!PART_NAME.test(name))
            throw new Error(`"${name}" is not a part name (namespace.local@major)`);
        return this.depth(name, 0);
    }
    has(name) {
        const slot = this.slots.get(name);
        if (!slot)
            return false;
        return slot.layers.get().length > 0;
    }
    list() {
        const out = [];
        for (const slot of this.slots.values())
            for (const l of slot.layers.get())
                out.push({ name: l.name, rank: l.rank, owner: l.owner });
        return out;
    }
    slot(name) {
        let s = this.slots.get(name);
        if (!s) {
            s = { layers: cell([]), at: [] };
            this.slots.set(name, s);
        }
        return s;
    }
    depth(name, d) {
        const slot = this.slot(name);
        return (slot.at[d] ??= dynamic(() => {
            const layer = slot.layers.get()[d];
            return layer ? this.wrap(layer, d) : Nothing;
        }));
    }
    // One component per layer and depth, so the drawn part keeps its identity until the layer at its depth changes.
    wrap(layer, d) {
        let byDepth = this.wrapped.get(layer);
        if (!byDepth) {
            byDepth = new Map();
            this.wrapped.set(layer, byDepth);
        }
        let c = byDepth.get(d);
        if (!c) {
            const next = this.depth(layer.name, d + 1);
            c = (props) => layer.impl(props, next);
            byDepth.set(d, c);
        }
        return c;
    }
}
const peek = (slot) => slot.layers.peek();
//# sourceMappingURL=parts.js.map