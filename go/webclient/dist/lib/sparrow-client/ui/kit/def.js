// Registers a kit default: the part at default rank, owned by sparrow, and the component that draws its top layer.
import { createComponent } from 'solid-js';
import { root } from './root.js';
export function def(name, impl) {
    root.parts.add(name, 'default', 'sparrow', (p) => createComponent(impl, p));
    return root.parts.component(name);
}
//# sourceMappingURL=def.js.map