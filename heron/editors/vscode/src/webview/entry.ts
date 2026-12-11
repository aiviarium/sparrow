// The entries of a form: how each asks for its value, by the `Spec` the host
// worked out from the schema, and the JSON it gives back (undefined where unset).
import { fromBase64, fromHex, toBase64, toHex } from "../../../../../go/cmd/sparrow/shell/view.js";
import type { ChoiceV, EntryFieldV, Spec } from "../hub/protocol";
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

/** An entry for the values of a spec, starting with `init`; `look` asks for the things an entry of a key inside it may be. */
export function field(spec: Spec, init: unknown, required = true, look?: Lookup): Field {
  if (spec.k === "input" && spec.lookup && look) return lookupField(spec, init, required, spec.lookup, look);
  const sub = (x: Spec, v: unknown, req = true) => field(x, v, req, look);
  switch (spec.k) {
    case "unit": return { el: h("span"), get: () => null };
    case "toggle": {
      const i = input("checkbox");
      i.checked = !!init;
      return { el: i, get: () => i.checked, control: i };
    }
    case "bytes": {
      // Bytes as hexadecimal digits or as the UTF-8 of text, or a file the person picks instead (bytes_controls).
      const holder = h("span", "bytes-entry");
      let cur: Field;
      const start = typeof init === "string" ? init : undefined;
      const pick = (asFile: boolean) => {
        if (asFile) cur = field({ k: "file" }, start, required);
        else if (spec.control === "hex") {
          const i = input("text", { placeholder: "Hexadecimal digits" });
          i.value = start === undefined ? "" : toHex(fromBase64(start));
          cur = {
            el: i, control: i,
            get: () => {
              if (!i.value.trim()) return required ? "" : undefined;
              const b = fromHex(i.value);
              if (!b) throw new Error("Enter hexadecimal digits, two for each byte.");
              return toBase64(b);
            },
          };
        } else {
          const t = field({ k: "input", control: spec.control }, start === undefined ? undefined : new TextDecoder().decode(fromBase64(start)), required);
          cur = { el: t.el, control: t.control, get: () => {
            const v = t.get();
            return v === undefined ? undefined : toBase64(new TextEncoder().encode(String(v)));
          } };
        }
        const other = h("button", "cmd", "Use a file") as HTMLButtonElement;
        other.type = "button";
        other.addEventListener("click", () => pick(true));
        holder.replaceChildren(cur.el, ...(asFile ? [] : [other]));
      };
      pick(false);
      return { el: holder, get: () => cur.get() };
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
      // Of a list, several, whose values it takes in the order the options came (form_options).
      const s = h("select") as HTMLSelectElement;
      s.multiple = !!spec.many;
      const was = spec.many && Array.isArray(init) ? init : [init];
      spec.options.forEach((o, n) => {
        const op = h("option", "", o.title) as HTMLOptionElement;
        op.value = String(n);
        op.selected = was.some((x) => same(o.value, x));
        s.append(op);
      });
      if (spec.many) return { el: s, get: () => Array.from(s.selectedOptions, (o) => spec.options[Number(o.value)].value), control: s };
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
      const rows = spec.fields.map((f) => ({ name: f.name, row: row(f.label, f.help, sub(f.spec, (init as Record<string, unknown> | undefined)?.[f.name], f.required), f.required, (init as Record<string, unknown> | undefined)?.[f.name] !== undefined) }));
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
      let got: Field | undefined;
      const pick = (start: unknown) => {
        const v = spec.variants.find((x) => x.name === sel.value);
        if (!v) return;
        got = sub(v.spec, start);
        holder.replaceChildren(...[v.help && h("small", "help", v.help), got.el].filter((k): k is HTMLElement => !!k));
      };
      sel.addEventListener("change", () => pick(undefined));
      pick(was[sel.value]);
      return { el: h("div", "union", sel, holder), get: () => (got ? { [sel.value]: got.get() } : undefined) };
    }
    case "list": {
      const m = many(Array.isArray(init) ? init : [], (v) => sub(spec.item, v), spec.max);
      return { el: m.el, get: m.get };
    }
    case "map": {
      const pairs = spec.pairs;
      const start = pairs ? (Array.isArray(init) ? init : []) : Object.entries((init && typeof init === "object" ? init : {}) as object);
      const m = many(start, (p: [unknown, unknown] = [undefined, undefined]) => {
        const k = sub(spec.key, p[0]);
        const v = sub(spec.value, p[1]);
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

/** What a page does for an entry of a key: asks the host for its things, and is told them by `fill`. */
export interface Lookup {
  ask(entry: string, text: string): void;
  /** Where the things the host tells go, by the entry's lookup key: every entry of that key, as the items of a list. */
  fills: Map<string, (options: ChoiceV[], search: boolean) => void>;
}

/** A key, typed, or picked among the things the host tells once the person turns to it, and again as they type where that narrows them (key_options). */
function lookupField(spec: Spec, init: unknown, required: boolean, name: string, look: Lookup): Field {
  const number = spec.k === "input" && spec.control === "number";
  const list = h("datalist");
  list.id = "k" + ++uid;
  const i = input(number ? "number" : "text", { autocomplete: "off", list: list.id });
  i.value = init === undefined ? "" : String(init);
  let asked = false;
  let search = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const before = look.fills.get(name);
  look.fills.set(name, (options, narrows) => {
    before?.(options, narrows);
    search = narrows;
    list.replaceChildren(...options.map((o) => {
      const op = h("option", "", o.title) as HTMLOptionElement;
      op.value = String(o.value);
      return op;
    }));
  });
  i.addEventListener("focus", () => {
    if (!asked) look.ask(name, "");
    asked = true;
  });
  i.addEventListener("input", () => {
    clearTimeout(timer);
    if (search) timer = setTimeout(() => look.ask(name, i.value.trim()), 250);
  });
  return { el: h("span", "", i, list), control: i, get: () => (i.value === "" ? (required && !number ? "" : undefined) : number ? Number(i.value) : i.value) };
}

/** The entries of a form; `was` holds what was entered before, by entry name, and `look` asks for the things an entry of a key may be. */
export function entries(list: EntryFieldV[], was: Record<string, unknown>, title: string, look?: Lookup): { els: Kid[]; read(): Record<string, unknown> } {
  const rows = list.map((e) => {
    const init = was[e.name] ?? e.initial;
    const f = field(e.spec, init, e.required, look);
    return { name: e.name, row: row(e.name ? e.label : e.label || title, e.help, f, e.required, init !== undefined) };
  });
  return { els: rows.map((r) => r.row.el), read: () => Object.fromEntries(rows.map((r) => [r.name, r.row.get()])) };
}
