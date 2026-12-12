// Forms and the entries of a view's state: drawn once and kept while the host sends the page again, so what a person
// entered stays; an entry bound to the state writes it as they type, and shows what another wrote where they aren't in it.
import type { Block, ChoiceV, EntryFieldV, Outcome } from "../hub/protocol";
import { attrs, h, icon, plainButton, problem, say, skeleton, spinner } from "./dom";
import { entries, field, row, type Entry, type Lookup } from "./entry";
import type { Part } from "./draw";
import { kid } from "./draw";

/** The entries of keys of each block, which the host's `options` fill. */
const lookups = new Map<string, Lookup>();
export const forgetLookup = (id: string) => lookups.delete(id);
export const lookupOf = (id: string): Lookup => {
  let l = lookups.get(id);
  if (!l) lookups.set(id, (l = { ask: (entry, text) => say.send({ t: "lookup", id, entry, text }), fills: new Map() }));
  return l;
};

/** The things the host told an entry of a key may be. */
export function fillOptions(id: string, entry: string, options: ChoiceV[], search: boolean) {
  lookups.get(id)?.fills.get(entry)?.(options, search);
}

/** Whether a person is in an element. */
const inside = (el: HTMLElement) => !!document.activeElement && el.contains(document.activeElement);

/** Sends what an entry holds as it changes, a little after the last key. */
function writes(el: HTMLElement, get: () => unknown, send: (v: unknown) => void) {
  let t: ReturnType<typeof setTimeout> | undefined;
  const go = () => {
    try {
      send(get());
    } catch {
      /* not a value yet */
    }
  };
  el.addEventListener("change", () => (clearTimeout(t), go()));
  el.addEventListener("input", () => (clearTimeout(t), (t = setTimeout(go, 200))));
}

const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

export function formPart(b: Extract<Block, { t: "form" }>): Omit<Part, "t" | "json"> {
  let cur = b;
  let spec = "";
  let es: { list: Entry[]; read(): Record<string, unknown> } = { list: [], read: () => ({}) };
  const look = lookupOf(b.id);
  let submitted: string | undefined;
  const head = h("div", "form-head");
  const progress = attrs(h("ol", "steps"), { "aria-label": "Steps" });
  const stepHead = h("div", "step-head");
  const fields = h("div", "fields");
  const out = attrs(h("div", "out"), { "aria-live": "polite" });
  const submit = attrs(h("button", "btn primary"), { type: "submit" }) as HTMLButtonElement;
  const back = plainButton("Back", "arrow-left", () => say.send({ t: "back", id: cur.id }));
  const cancel = plainButton("Cancel", undefined, () => el.dispatchEvent(new CustomEvent("sparrow-close", { bubbles: true })));
  const help = h("details", "prompt-help");
  const buttons = h("div", "buttons", help, cancel, back, submit);
  const el = attrs(h("form", "form", head, progress, stepHead, fields, out, buttons), { novalidate: true }) as HTMLFormElement;

  const read = (): Record<string, unknown> => {
    try {
      return es.read();
    } catch {
      return {};
    }
  };

  const draw = (x: typeof b) => {
    if (x.created && x.created !== cur.created) {
      const e = es.list[0];
      if (e && submitted !== undefined && e.get() === submitted) e.field.set?.("");
      submitted = undefined;
    }
    cur = x;
    el.className = `form${x.presented ? " presented" : x.prompt ? " prompt" : " inline"}`;
    el.setAttribute("aria-label", x.label);
    head.replaceChildren(...[!x.presented && !x.prompt && x.entries.length > 0 && h("h2", "", x.icon && icon(x.icon), x.label), x.summary && h("p", "sub", x.summary)].filter((k): k is HTMLElement => !!k));
    const single = x.prompt && x.entries[0];
    help.hidden = !single || !single.help;
    if (single && single.help) {
      const name = single.label + " help";
      help.replaceChildren(attrs(h("summary", "btn quiet icon-only", icon("info")), { "aria-label": name, title: name }), h("small", "", single.help));
    }
    head.hidden = !head.children.length;
    if (x.status.state !== "done") {
      spec = "";
      fields.replaceChildren(x.status.state === "error" && x.status.error ? problem(x.status.error, () => say.send({ t: "signIn" }), () => say.send({ t: "retry", id: x.id })) : skeleton("lines", 3));
    } else {
      const now = JSON.stringify(x.entries.map((e) => ({ ...e, initial: e.bound ? undefined : e.initial })));
      if (now !== spec) {
        const was = spec ? read() : {};
        spec = now;
        es = entries(x.entries, was, x.label, look);
        fields.replaceChildren(...es.list.map((e) => e.el));
        for (const e of es.list) if (x.entries.find((y) => y.name === e.name)?.bound) writes(e.el, e.get, (value) => say.send({ t: "set", id: cur.id, entry: e.name, value }));
      } else {
        // An entry bound to the state shows what it holds, whoever wrote it, where the person isn't in it.
        for (const e of es.list) {
          const want = x.entries.find((y) => y.name === e.name);
          if (!want?.bound || inside(e.el) || !e.field.set) continue;
          let now2: unknown;
          try {
            now2 = e.get();
          } catch {
            continue;
          }
          if (!same(now2, want.initial) && want.initial !== undefined) e.field.set(want.initial);
        }
      }
      for (const e of es.list) e.el.hidden = !!x.steps && x.entries.find((y) => y.name === e.name)?.step !== x.step;
    }
    const last = !x.steps || x.step >= x.steps.length - 1;
    progress.hidden = !x.steps;
    if (x.steps)
      progress.replaceChildren(...x.steps.map((s, i) => attrs(h("li", i < x.step ? "done" : "", h("span", "n", i < x.step ? icon("check") : String(i + 1)), h("span", "what", s.title)), { "aria-current": i === x.step ? "step" : undefined })));
    const st = x.steps?.[x.step];
    stepHead.textContent = st?.summary ?? "";
    stepHead.hidden = !st?.summary;
    const running = x.out?.kind === "running";
    submit.className = `btn ${last && x.emphasis === "danger" ? "danger" : "primary"}`;
    submit.replaceChildren(...[running ? spinner() : icon(last ? (x.icon ?? "check") : "arrow-right"), h("span", "label", last ? x.submit : "Next")]);
    submit.disabled = running || !!x.disabled || x.status.state !== "done";
    back.hidden = !x.steps || x.step === 0;
    cancel.hidden = !x.presented;
    cancel.querySelector(".label")!.textContent = x.out?.kind === "result" ? "Close" : "Cancel";
    el.setAttribute("aria-busy", String(running));
    out.replaceChildren(...outcome(x.out, x.id));
    buttons.hidden = !x.entries.length && !!x.out && x.out.kind === "result";
  };

  el.addEventListener("submit", (ev) => {
    ev.preventDefault();
    if (cur.out?.kind === "running") return;
    let entered: Record<string, unknown>;
    try {
      entered = es.read();
    } catch (err) {
      return out.replaceChildren(h("p", "invalid", icon("error"), err instanceof Error ? err.message : String(err)));
    }
    const value = cur.entries.length === 1 && entered[cur.entries[0].name];
    submitted = typeof value === "string" ? value : undefined;
    say.send({ t: "submit", id: cur.id, entered });
  });
  // Ctrl+Enter sends the form from a text area too.
  el.addEventListener("keydown", (ev) => {
    if (ev.key === "Enter" && (ev.ctrlKey || ev.metaKey)) (ev.preventDefault(), el.requestSubmit());
  });
  draw(b);
  return { el, update: (x) => draw(x as typeof b), dispose: () => { lookups.delete(b.id); } };
}

function outcome(o: Outcome | undefined, id: string): (HTMLElement | string)[] {
  if (!o) return [];
  switch (o.kind) {
    case "running": return []; // The submit button already shows progress.
    case "done": return [h("p", "ok", icon("pass-filled"), " ", o.text)];
    case "invalid": return [attrs(h("ul", "invalid", ...o.messages.map((m) => h("li", "", icon("error"), " ", m))), { role: "alert" })];
    case "error": return [problem(o.problem, () => say.send({ t: "signIn" }), () => say.send({ t: "retry", id }))];
    case "result": return [h("div", "result", kid(o.block))];
  }
}

/** One value of the view's state a person sets: written as they change it. */
export function inputPart(b: Extract<Block, { t: "input" }>): Omit<Part, "t" | "json"> {
  let cur = b;
  let spec = "";
  let f: ReturnType<typeof field> | undefined;
  const el = h("div", "input-el");
  const build = (x: typeof b) => {
    const e: EntryFieldV = x.entry;
    f = field(e.spec, x.value, true, undefined, e.placeholder);
    const r = row(e.label, e.help, f, true, true);
    if (!e.label && e.placeholder) {
      r.el.querySelector(".head")?.remove();
      f.control?.setAttribute("aria-label", e.placeholder);
    }
    if (e.spec.k === "input" && e.spec.control === "text") {
      // A search box: its icon, and Escape to empty it.
      r.el.classList.add("search-row");
      const c = f.control as HTMLInputElement;
      c.type = "search";
      c.addEventListener("keydown", (ev) => ev.key === "Escape" && c.value && (ev.stopPropagation(), (c.value = ""), c.dispatchEvent(new Event("change"))));
    }
    el.replaceChildren(r.el);
    writes(r.el, () => f!.get(), (value) => say.send({ t: "set", id: cur.id, value }));
  };
  const draw = (x: typeof b) => {
    cur = x;
    const now = JSON.stringify(x.entry);
    if (now !== spec) {
      spec = now;
      build(x);
    } else if (f?.set && !inside(el)) {
      let had: unknown;
      try {
        had = f.get();
      } catch {
        return;
      }
      if (!same(had, x.value)) f.set(x.value);
    }
  };
  draw(b);
  return { el, update: (x) => draw(x as typeof b), dispose: () => { lookups.delete(b.id); } };
}
