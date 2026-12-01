// The UI contract for web modules (spec/ui.md), exported from @aiviarium/sparrow-client/ui.
import { cell } from './cell.js';
import * as kit from './kit.js';
import * as primitives from './primitives.js';
import * as controls from './controls.js';
import * as overlays from './overlays.js';
import * as data from './data.js';
import * as text from './text.js';
import * as widgets from './widgets.js';
import * as forms from './forms.js';
import * as navigation from './navigation.js';
import * as tabs from './tabs.js';
import * as menus from './menus.js';
import * as shell from './shell.js';
import { UiHandle, root } from './root.js';
export * from './kit.js';
export * from './primitives.js';
export * from './controls.js';
export * from './overlays.js';
export * from './data.js';
export * from './text.js';
export * from './widgets.js';
export * from './forms.js';
export * from './navigation.js';
export * from './tabs.js';
export * from './menus.js';
export * from './shell.js';
export { escLayer, closeTopLayer, openLayers } from './layers.js';
export { APPEARANCE_DEFAULTS, appearance, applyAppearance, createAppearance, resolveTheme } from './appearance.js';
export { PlaceArea, PlaceList, RailButton, ViewRail, ensureOutlet, mount } from './area.js';
export { FIELD_KINDS, JsonText, fieldsFor, grouped, problemsAt, startValues, structValue, titleOf, validate, withChoices } from './fields.js';
export { Collection, Contributions, Nav, bindNavKeys, typingIn, keyTaken, decodeLocation, encodeLocation, } from './nav.js';
export { MIN_COLUMN, allState, canSort, cellValue, compareValues, gestureOf, listSlots, moveIndex, nextSort, resizeWidth, rowKeys, selectRows, sortRows, sortValueOf, typeahead, } from './lists.js';
export { indexAt, offsetsOf, revealDelta, scrollParent, windowAt, windowed } from './virtual.js';
export { createSteps } from './steps.js';
export { Terminal, FRAME, encodeFrame, frameReader, hcFrames, terminalLook } from './terminal.js';
export { highlight, knownLanguage } from './highlight.js';
export { PHONE_BOUNDS, PHONE_QUERY, PHONE_SCALE, TOUCH_QUERY, forcePhone, keyboardInset, phone, sheetOr, touchScreen, trackViewport, watchPhone } from './phone.js';
export { EDGE_WIDTH, LOCK_DISTANCE, LONG_PRESS_MS, edgeFollow, edgeSwipe, lockDirection, longPress, rowSwipe, swipeBack } from './gestures.js';
export { PART_NAME, PartRegistry } from './parts.js';
export { UiHandle, UiRoot, root } from './root.js';
const KIT = Object.fromEntries([...Object.entries(kit), ...Object.entries(primitives), ...Object.entries(controls), ...Object.entries(overlays), ...Object.entries(data), ...Object.entries(text), ...Object.entries(widgets), ...Object.entries(forms), ...Object.entries(navigation), ...Object.entries(tabs), ...Object.entries(menus), ...Object.entries(shell)].filter(([k]) => /^[A-Z]/.test(k)));
const withKit = (h) => Object.assign(h, KIT);
const byHost = new WeakMap();
/** The facet name a module may name parts and contributions under: its facet, without a hub's peer prefix. */
export const namespaceOf = (facet) => facet.replace(/^[^/]*\//, '');
/**
 * The UI handle for a module (spec/ui.md 1). Everything it registers is removed when the module is disposed. It
 * has shell rank when the schema's top-level `web.ui.shell` names the module (section 6).
 */
export function uiFor(host) {
    const known = byHost.get(host);
    if (known)
        return known;
    const shell = host.schema.annotations['web.ui.shell'];
    const id = host.module.id;
    const isShell = typeof shell === 'string' && (shell === id || shell === namespaceOf(id));
    const h = withKit(new UiHandle(root, { owner: id, namespace: namespaceOf(host.module.facet), shell: isShell }));
    host.onDispose(() => h.dispose());
    byHost.set(host, h);
    return h;
}
/** A handle with shell rank for the client's own code, such as the hub workspace or a desktop shell. */
export function shellUi(owner = 'shell') {
    return withKit(new UiHandle(root, { owner, shell: true }));
}
/** A reactive list keyed by `key`, for a table fed by a stream (spec/ui.md 3.1). */
export function keyedRows(key, initial = []) {
    const rows = cell(initial);
    return {
        rows: () => rows.get(),
        upsert(row) {
            const k = key(row);
            const cur = rows.peek();
            const i = cur.findIndex((r) => key(r) === k);
            rows.set(i < 0 ? [...cur, row] : cur.map((r, j) => (j === i ? row : r)));
        },
        remove(k) {
            rows.set(rows.peek().filter((r) => key(r) !== k));
        },
        reset(next) {
            rows.set(next);
        },
    };
}
//# sourceMappingURL=index.js.map