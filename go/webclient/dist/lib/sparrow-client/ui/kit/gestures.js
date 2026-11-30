// Touch gestures for phones, after Nocturne's lib/gestures.ts and lib/swipe.ts: the decisions as pure functions, so
// they are tested without a finger, and small pointer helpers built on them and on ui-sdk's velocity tracker.
// Distances are px, velocities px per ms (positive: right or down). Sheets and their snap points are ui-sdk's.
import { createVelocityTracker, rubberBand } from '@ui-sdk/solid/gesture';
/** Movement before a gesture picks a direction; until then a scroll can still win. */
export const LOCK_DISTANCE = 10;
/** The strip at the left edge of a screen where a swipe back starts. */
export const EDGE_WIDTH = 24;
/** How long a finger rests before a press opens a menu. */
export const LONG_PRESS_MS = 500;
/** Which way a drag goes once it has moved far enough, or null while it is undecided. */
export function lockDirection(dx, dy) {
    if (Math.hypot(dx, dy) < LOCK_DISTANCE)
        return null;
    return Math.abs(dx) > Math.abs(dy) ? 'x' : 'y';
}
/**
 * Whether a swipe from the left edge goes back when the finger lifts: past 35% of the width, or a flick to the right
 * faster than 0.5 px/ms that moved at least 24px. A flick back to the left cancels however far it went.
 */
export function swipeBack(g) {
    if (g.vx < -0.3)
        return 'cancel';
    if (g.dx >= g.width * 0.35)
        return 'back';
    if (g.vx > 0.5 && g.dx >= 24)
        return 'back';
    return 'cancel';
}
/**
 * A row reveals its trailing actions when dragged left past half their width, its leading ones when dragged right; a
 * drag past 60% of the row, or a fast flick past the actions, runs the first action on that side (a full swipe). A
 * side without actions does not open.
 */
export function rowSwipe(g) {
    const left = g.dx < 0;
    const reveal = left ? g.trailing : g.leading;
    if (!reveal)
        return 'close';
    const d = Math.abs(g.dx);
    const fast = left ? g.vx < -0.8 : g.vx > 0.8;
    if (d >= g.width * 0.6 || (fast && d > reveal))
        return left ? 'full-trailing' : 'full-leading';
    if (d >= reveal / 2 || (fast && d > 16))
        return left ? 'trailing' : 'leading';
    return 'close';
}
/** How far the screen follows an edge swipe: with the finger, then slower past the width (a rubber band). */
export function edgeFollow(dx, width) {
    if (dx <= 0)
        return 0;
    return dx <= width ? dx : width + rubberBand(dx - width, width);
}
/**
 * A long press on a touch screen: `onPress` runs when a finger rests 500ms without moving more than 8px. A mouse
 * never long-presses; it right-clicks. The click that ends the press is swallowed. Returns the remover.
 */
export function longPress(el, onPress) {
    let timer;
    let start;
    let fired = false;
    const end = () => {
        clearTimeout(timer);
        timer = undefined;
        start = undefined;
    };
    const down = (e) => {
        if (e.pointerType === 'mouse')
            return;
        fired = false;
        start = { x: e.clientX, y: e.clientY };
        const target = e.target;
        timer = setTimeout(() => {
            fired = true;
            const at = start;
            end();
            onPress(at, target);
        }, LONG_PRESS_MS);
    };
    const move = (e) => {
        if (start && Math.hypot(e.clientX - start.x, e.clientY - start.y) > 8)
            end();
    };
    const click = (e) => {
        if (!fired)
            return;
        fired = false;
        e.preventDefault();
        e.stopPropagation();
    };
    // A long press would also open the browser's own menu.
    const menu = (e) => {
        if (fired || timer)
            e.preventDefault();
    };
    el.addEventListener('pointerdown', down);
    el.addEventListener('pointermove', move);
    el.addEventListener('pointerup', end);
    el.addEventListener('pointercancel', end);
    el.addEventListener('click', click, true);
    el.addEventListener('contextmenu', menu);
    return () => {
        end();
        el.removeEventListener('pointerdown', down);
        el.removeEventListener('pointermove', move);
        el.removeEventListener('pointerup', end);
        el.removeEventListener('pointercancel', end);
        el.removeEventListener('click', click, true);
        el.removeEventListener('contextmenu', menu);
    };
}
/**
 * The back gesture: a touch that starts within 24px of the left edge and moves right goes back when let go far
 * enough or fast enough (swipeBack). A vertical move first leaves the page to scroll. Returns the remover.
 */
export function edgeSwipe(el, o) {
    let g;
    const vx = createVelocityTracker();
    const down = (e) => {
        if (e.pointerType === 'mouse' || !o.enabled())
            return;
        const box = el.getBoundingClientRect();
        if (e.clientX - box.left > EDGE_WIDTH)
            return;
        g = { x: e.clientX, y: e.clientY, id: e.pointerId, locked: null };
        vx.reset();
        vx.add(e.timeStamp, e.clientX);
    };
    const move = (e) => {
        if (!g || e.pointerId !== g.id)
            return;
        const dx = e.clientX - g.x;
        if (!g.locked) {
            g.locked = lockDirection(dx, e.clientY - g.y);
            if (g.locked === 'y') {
                g = undefined;
                return;
            }
            if (!g.locked)
                return;
            try {
                el.setPointerCapture(e.pointerId);
            }
            catch { }
        }
        vx.add(e.timeStamp, e.clientX);
        o.onProgress?.(edgeFollow(dx, el.clientWidth));
    };
    const up = (e) => {
        if (!g || e.pointerId !== g.id)
            return;
        const moved = g.locked === 'x';
        const dx = e.clientX - g.x;
        g = undefined;
        o.onProgress?.(0);
        if (moved && swipeBack({ dx, vx: vx.velocity(e.timeStamp), width: el.clientWidth }) === 'back')
            o.onBack();
    };
    const cancel = () => {
        g = undefined;
        o.onProgress?.(0);
    };
    el.addEventListener('pointerdown', down);
    el.addEventListener('pointermove', move);
    el.addEventListener('pointerup', up);
    el.addEventListener('pointercancel', cancel);
    return () => {
        el.removeEventListener('pointerdown', down);
        el.removeEventListener('pointermove', move);
        el.removeEventListener('pointerup', up);
        el.removeEventListener('pointercancel', cancel);
    };
}
//# sourceMappingURL=gestures.js.map