// The entries of a form: how each asks for its value, by the `Spec` the host
// worked out from the schema, and the JSON it gives back (undefined where unset).
import type { EntryFieldV, Spec } from "../hub/protocol";
import { h, type Kid } from "./dom";

export interface Field {
  el: HTMLElement;
  /** The JSON value, or undefined where unset. It throws a message for a value that can't be read. */
  get(): unknown;
  /** What a label points at. */
  control?: HTMLElement;
}

let uid = 0;
const same = (a: unknown, b: unknown) => JSON.stringify(a) === JSON.stringify(b);

function input(type: string, attrs: Record<string, string | number | undefined> = {}): HTMLInputElement {
  const i = h("input") as HTMLInputElement;
  i.type = type;
  for (const [k, v] of Object.entries(attrs)) if (v !== undefined) i.setAttribute(k, String(v));
  return i;
}

const placeholders: Record<string, string> = { time: "12:30:00Z", date_time: "2026-01-31T12:30:00Z" };

/** An entry for the values of a spec, starting with `init`. */
export function field(spec: Spec, init: unknown, required = true): Field {
  switch (spec.k) {
    case "unit": return { el: h("span"), get: () => null };
    case "toggle": {
      const i = input("checkbox");
      i.checked = !!init;
      return { el: i, get: () => i.checked, control: i };
    }
    case "file": {
      const i = input("file");
      let data = typeof init === "string" ? init : undefined;
      i.addEventListener("change", () => {
        const f = i.files?.[0];
        if (!f) return void (data = undefined);
        const r = new FileReader();
        r.onload = () => void (data = String(r.result).replace(/^data:[^,]*,/, ""));
        r.readAsDataURL(f);
      });
      return { el: i, get: () => data, control: i };
    }
    case "choice": {
      const s = h("select") as HTMLSelectElement;
      spec.options.forEach((o, n) => {
        const op = h("option", "", o.title) as HTMLOptionElement;
        op.value = String(n);
        op.selected = same(o.value, init);
        s.append(op);
      });
      return { el: s, get: () => spec.options[Number(s.value)]?.value, control: s };
    }
    case "input": {
      if (spec.control === "number") {
        const i = input("number", { step: spec.integer ? 1 : "any", min: spec.min, max: spec.max });
        i.value = typeof init === "number" ? String(init) : "";
        return { el: i, get: () => (i.value === "" ? undefined : Number(i.value)), control: i };
      }
      if (spec.control === "multiline" || spec.control === "markdown" || spec.control === "code") {
        const t = h("textarea", spec.control === "code" ? "code" : "") as HTMLTextAreaElement;
        t.value = typeof init === "string" ? init : "";
        return { el: t, get: () => (t.value === "" && !required ? undefined : t.value), control: t };
      }
      const i = input(spec.control === "secret" ? "password" : spec.control === "date" ? "date" : "text", { placeholder: placeholders[spec.control] });
      i.value = typeof init === "string" ? init : "";
      return { el: i, get: () => (i.value === "" && !required ? undefined : i.value), control: i };
    }
    case "struct": {
      const rows = spec.fields.map((f) => ({ name: f.name, row: row(f.label, f.help, field(f.spec, (init as Record<string, unknown> | undefined)?.[f.name], f.required), f.required, (init as Record<string, unknown> | undefined)?.[f.name] !== undefined) }));
      return {
        el: h("fieldset", "group", ...rows.map((r) => r.row.el)),
        get: () => Object.fromEntries(rows.map((r) => [r.name, r.row.get()]).filter((x) => x[1] !== undefined)),
      };
    }
    case "union": {
      const was = init && typeof init === "object" ? (init as Record<string, unknown>) : {};
      const sel = h("select") as HTMLSelectElement;
      sel.setAttribute("aria-label", "Variant");
      spec.variants.forEach((v) => {
        const op = h("option", "", v.label) as HTMLOptionElement;
        op.value = v.name;
        op.selected = v.name in was;
        sel.append(op);
      });
      const holder = h("div", "variant");
      let sub: Field | undefined;
      const pick = (start: unknown) => {
        const v = spec.variants.find((x) => x.name === sel.value);
        if (!v) return;
        sub = field(v.spec, start);
        holder.replaceChildren(...[v.help && h("small", "help", v.help), sub.el].filter((k): k is HTMLElement => !!k));
      };
      sel.addEventListener("change", () => pick(undefined));
      pick(was[sel.value]);
      return { el: h("div", "union", sel, holder), get: () => (sub ? { [sel.value]: sub.get() } : undefined) };
    }
    case "list": {
      const m = many(Array.isArray(init) ? init : [], (v) => field(spec.item, v), spec.max);
      return { el: m.el, get: m.get };
    }
    case "map": {
      const pairs = spec.pairs;
      const start = pairs ? (Array.isArray(init) ? init : []) : Object.entries((init && typeof init === "object" ? init : {}) as object);
      const m = many(start, (p: [unknown, unknown] = [undefined, undefined]) => {
        const k = field(spec.key, p[0]);
        const v = field(spec.value, p[1]);
        return { el: h("span", "pair", k.el, v.el), get: () => [k.get(), v.get()] };
      }, spec.max);
      return { el: m.el, get: () => (pairs ? m.get() : Object.fromEntries(m.get() as [string, unknown][])) };
    }
    case "json": {
      const t = h("textarea", "code") as HTMLTextAreaElement;
      t.value = init === undefined ? "" : JSON.stringify(init);
      t.placeholder = "JSON";
      return {
        el: t, control: t,
        get: () => {
          try {
            return t.value.trim() ? JSON.parse(t.value) : undefined;
          } catch {
            throw new Error("The JSON entered is not valid.");
          }
        },
      };
    }
  }
}

/** Items to add and remove. */
function many<T>(inits: T[], make: (v?: T) => Field, max = Infinity): { el: HTMLElement; get(): unknown[] } {
  const box = h("div", "many");
  const rows: Field[] = [];
  const add = (v?: T) => {
    const r = make(v);
    const rm = h("button", "cmd", "Remove") as HTMLButtonElement;
    rm.type = "button";
    const w = h("div", "item", r.el, rm);
    rm.addEventListener("click", () => {
      rows.splice(rows.indexOf(r), 1);
      w.remove();
    });
    rows.push(r);
    box.append(w);
  };
  inits.forEach((v) => add(v));
  const plus = h("button", "cmd", "Add") as HTMLButtonElement;
  plus.type = "button";
  plus.addEventListener("click", () => rows.length < max && add());
  return { el: h("div", "", box, plus), get: () => rows.map((r) => r.get()) };
}

/** A labelled entry, with its help, a mark where it's required and a way to leave it unset where it's optional. */
export function row(label: string, help: string | undefined, f: Field, required: boolean, on: boolean): { el: HTMLElement; get(): unknown } {
  const id = "e" + ++uid;
  if (f.control) f.control.id = id;
  const box = required ? f.el : h("fieldset", "bare", f.el);
  const use = required ? undefined : input("checkbox");
  if (use) {
    use.checked = on;
    use.setAttribute("aria-label", "Set " + label);
    (box as HTMLFieldSetElement).disabled = !on;
    use.addEventListener("change", () => ((box as HTMLFieldSetElement).disabled = !use.checked));
  }
  const text = h(f.control ? "label" : "span", "label", label, required && h("b", "req", "*"));
  if (f.control) text.setAttribute("for", id);
  return { el: h("div", "row", h("div", "head", use, text), help && h("small", "help", help), box), get: () => (required || use?.checked ? f.get() : undefined) };
}

/** The entries of a form; `was` holds what was entered before, by entry name. */
export function entries(list: EntryFieldV[], was: Record<string, unknown>, title: string): { els: Kid[]; read(): Record<string, unknown> } {
  const rows = list.map((e) => {
    const init = was[e.name] ?? e.initial;
    return { name: e.name, row: row(e.name ? e.label : e.label || title, e.help, field(e.spec, init, e.required), e.required, init !== undefined) };
  });
  return { els: rows.map((r) => r.row.el), read: () => Object.fromEntries(rows.map((r) => [r.name, r.row.get()])) };
}
