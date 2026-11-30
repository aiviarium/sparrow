// The step machine of a flow (sparrow.flow@1): which step it is on, going on once a step's check passes, back,
// the work a step starts with its busy state and error, and what Flow needs to draw the progress line.
import { createMemo, createSignal } from 'solid-js';
const message = (e) => (e instanceof Error ? e.message : String(e));
/** A flow's steps. Call it in a component or a root: it makes signals. */
export function createSteps(o) {
    const first = () => o.steps()[0];
    const [cur, setCur] = createSignal(first());
    const step = () => cur();
    const [busy, setBusy] = createSignal(false);
    const [error, setError] = createSignal();
    let running = false;
    const describe = o.describe ?? message;
    // A step that went from the list, after a choice, counts as the last one before it.
    const index = createMemo(() => {
        const l = o.steps();
        const i = l.indexOf(step());
        return i < 0 ? 0 : i;
    });
    const isFinal = () => (o.final ?? []).includes(step());
    const go = (s) => {
        setError(undefined);
        setCur(s);
    };
    const by = (n) => {
        const l = o.steps();
        const at = l.indexOf(step());
        const to = l[Math.max(0, Math.min(l.length - 1, (at < 0 ? 0 : at) + n))];
        if (to !== undefined)
            go(to);
    };
    const run = async (work) => {
        if (running)
            return undefined;
        running = true;
        setBusy(true);
        setError(undefined);
        try {
            return await work();
        }
        catch (e) {
            setError(describe(e));
            return undefined;
        }
        finally {
            running = false;
            setBusy(false);
        }
    };
    return {
        step,
        is: (s) => step() === s,
        index,
        flowSteps: () => o.steps().map((id) => ({ id, label: o.label(id) })),
        onBack: () => (isFinal() || index() === 0 ? undefined : () => by(-1)),
        closeLabel: () => (isFinal() ? 'Close' : 'Cancel'),
        go,
        next: async (check) => {
            if (running)
                return false;
            const from = step();
            setError(undefined);
            if (check) {
                let r;
                try {
                    r = check();
                }
                catch (e) {
                    setError(describe(e));
                    return false;
                }
                if (r instanceof Promise) {
                    // Only a check that waits makes the step busy.
                    let ok = false;
                    const pending = r;
                    await run(async () => {
                        ok = (await pending) !== false;
                    });
                    // A step changed while the check ran (the flow was left, say) stays where it went.
                    if (!ok || step() !== from)
                        return false;
                }
                else if (r === false)
                    return false;
            }
            by(1);
            return true;
        },
        back: () => {
            if (!isFinal())
                by(-1);
        },
        run,
        busy,
        error,
        setError: (e) => setError(e),
        reset: () => {
            running = false;
            setBusy(false);
            go(first());
        },
    };
}
//# sourceMappingURL=steps.js.map