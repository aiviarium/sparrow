// The entries of a form: how each asks for its value, by the `Spec` the host
// worked out from the schema, and the JSON it gives back (undefined where unset).
import { fromBase64, fromHex, mapValue, toBase64, toHex } from "../../../../../go/cmd/sparrow/shell/view.js";
import { parameterField } from "../../../../../go/cmd/sparrow/shell/parameters.js";
import type { ChoiceV, EntryFieldV, Spec } from "../hub/protocol";
import { attrs, h, icon, plainButton, type Kid } from "./dom";

export interface Field {
  el: HTMLElement;
  /** The JSON value, or undefined where unset. It throws a message for a value that can't be read. */
  get(): unknown;
  /** Shows a value another wrote, such as the view's state; only simple entries can. */
  set?(v: unknown): void;
  /** What a label points at. */
  control?: HTMLElement;
  /** It says itself when it is unset, so an optional one needs no box to tick. */
  plain?: boolean;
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
export function field(spec: Spec, init: unknown, required = true, look?: Lookup, placeholder?: string, mapItem = false): Field {
  if (spec.k === "input" && spec.lookup && look) return lookupField(spec, init, spec.lookup, look);
  const sub = (x: Spec, v: unknown, req = true) => field(x, v, req, look);
  switch (spec.k) {
    case "unit": return { el: h("span"), get: () => null, plain: true };
    case "toggle": {
      const i = input("checkbox");
      i.checked = !!init;
      let touched = init !== undefined;
      i.addEventListener("change", () => (touched = true));
      const sw = h("label", "switch", i, h("span", "track"));
      return { el: sw, get: () => (required || touched ? i.checked : undefined), set: (v) => (i.checked = !!v), control: i, plain: true };
    }
    case "slider": {
      const i = input("range", { min: spec.min, max: spec.max, step: spec.step ?? "any" });
      const out = h("output", "slider-value");
      const show = () => (out.textContent = i.value);
      i.value = typeof init === "number" ? String(init) : String(spec.min);
      show();
      i.addEventListener("input", show);
      return { el: h("span", "slider", i, out), get: () => Number(i.value), set: (v) => ((i.value = String(v)), show()), control: i, plain: true };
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
        const other = plainButton("Use a File", "file", () => pick(true), "btn quiet");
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
      const was = spec.many && Array.isArray(init) ? init : [init];
      if (spec.many) {
        const boxes = spec.options.map((o) => {
          const c = input("checkbox");
          c.checked = was.some((x) => same(o.value, x));
          return { o, c, el: h("label", "check", c, o.icon && icon(o.icon), o.title) };
        });
        return {
          el: h("div", "checks", ...boxes.map((b) => b.el)), plain: true,
          get: () => boxes.filter((b) => b.c.checked).map((b) => b.o.value),
          set: (v) => boxes.forEach((b) => (b.c.checked = Array.isArray(v) && v.some((x) => same(b.o.value, x)))),
        };
      }
      // A few short choices side by side, as one segmented control; more in a drop-down.
      if (required && spec.options.length <= 4 && spec.options.every((o) => o.title.length <= 16)) {
        const name = "c" + ++uid;
        const opts = spec.options.map((o, n) => {
          const r = input("radio", { name, value: n });
          r.checked = same(o.value, init);
          return { o, r, el: h("label", "seg", r, o.icon && icon(o.icon), h("span", "", o.title)) };
        });
        if (!opts.some((x) => x.r.checked) && required && opts[0]) opts[0].r.checked = true;
        const box = h("div", "segmented", ...opts.map((x) => x.el));
        box.setAttribute("role", "radiogroup");
        return {
          el: box, plain: true, control: opts[0]?.r,
          get: () => opts.find((x) => x.r.checked)?.o.value,
          set: (v) => opts.forEach((x) => (x.r.checked = same(x.o.value, v))),
        };
      }
      const s = h("select") as HTMLSelectElement;
      if (!required) s.append(Object.assign(h("option", "", "—") as HTMLOptionElement, { value: "" }));
      spec.options.forEach((o, n) => {
        const op = h("option", "", o.title) as HTMLOptionElement;
        op.value = String(n);
        op.selected = was.some((x) => same(o.value, x));
        s.append(op);
      });
      const pick = (v: unknown) => (s.value = String(spec.options.findIndex((o) => same(o.value, v))));
      if (init === undefined && !required) s.value = "";
      return { el: s, get: () => (s.value === "" ? undefined : spec.options[Number(s.value)]?.value), set: pick, control: s, plain: true };
    }
    case "input": {
      if (spec.control === "number") {
        const i = input("number", { step: spec.integer ? 1 : "any", min: spec.min, max: spec.max, placeholder });
        i.value = typeof init === "number" ? String(init) : "";
        return { el: i, get: () => (i.value === "" ? undefined : Number(i.value)), set: (v) => (i.value = v === undefined ? "" : String(v)), control: i, plain: true };
      }
      if (spec.control === "multiline" || spec.control === "markdown" || spec.control === "code") {
        const t = h("textarea", spec.control === "code" ? "code" : "") as HTMLTextAreaElement;
        t.value = typeof init === "string" ? init : "";
        if (placeholder) t.placeholder = placeholder;
        t.rows = spec.control === "multiline" ? 3 : 8;
        return { el: t, get: () => (t.value === "" && !required ? undefined : t.value), set: (v) => (t.value = typeof v === "string" ? v : ""), control: t, plain: true };
      }
      const i = input(spec.control === "secret" ? "password" : spec.control === "date" ? "date" : "text", { placeholder: placeholder ?? placeholders[spec.control] });
      i.value = typeof init === "string" ? init : "";
      return { el: i, get: () => (i.value === "" && !required ? undefined : i.value), set: (v) => (i.value = typeof v === "string" ? v : ""), control: i, plain: true };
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
      if (mapItem && init === undefined) {
        const prompt = new Option("Choose type", "", true, true);
        prompt.disabled = true;
        sel.append(prompt);
      }
      spec.variants.forEach((v) => {
        const op = h("option", "", v.label) as HTMLOptionElement;
        op.value = v.name;
        op.selected = Object.hasOwn(was, v.name);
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
      return { el: h("div", "union", sel, holder), get: () => (got ? { [sel.value]: got.get() } : undefined), control: sel };
    }
    case "list": {
      const m = many(Array.isArray(init) ? init : [], (v) => sub(spec.item, v), spec.max);
      return { el: m.el, get: m.get };
    }
    case "map": {
      const pairs = spec.pairs;
      const start = pairs ? (Array.isArray(init) ? init : []) : Object.entries((init && typeof init === "object" ? init : {}) as object);
      const m = many(start, (p: [unknown, unknown] = [undefined, undefined]) => {
        const k = field(spec.key, p[0], true, look, "Key");
        const v = field(spec.value, p[1], true, look, "Value", true);
        k.control?.setAttribute("aria-label", "Key");
        v.control?.setAttribute("aria-label", "Value");
        return { el: h("span", "pair", k.el, v.el), get: () => [k.get(), v.get()] };
      }, spec.max);
      return { el: m.el, get: () => mapValue(m.get() as [unknown, unknown][], pairs) };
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
    const rm = plainButton("", "close", () => {
      rows.splice(rows.indexOf(r), 1);
      w.remove();
    }, "btn quiet icon-only", "Remove");
    const w = h("div", "item", r.el, rm);
    rows.push(r);
    box.append(w);
  };
  inits.forEach((v) => add(v));
  const plus = plainButton("Add", "add", () => rows.length < max && add(), "btn quiet");
  return { el: h("div", "", box, plus), get: () => rows.map((r) => r.get()) };
}

/** A labelled entry, with its help and a mark where it's optional; an optional entry that can't say it's unset has a box to tick to set it. */
export function row(label: string, help: string | undefined, f: Field, required: boolean, on: boolean): { el: HTMLElement; get(): unknown } {
  const id = "e" + ++uid;
  if (f.control) f.control.id = id;
  const ticks = !required && !f.plain;
  const box = ticks ? h("fieldset", "bare", f.el) : f.el;
  const use = ticks ? (h("input") as HTMLInputElement) : undefined;
  if (use) {
    use.type = "checkbox";
    use.checked = on;
    use.setAttribute("aria-label", "Set " + label);
    use.id = id + "use";
    const toggle = () => { box.hidden = (box as HTMLFieldSetElement).disabled = !use.checked; };
    toggle();
    use.addEventListener("change", toggle);
  }
  const text = h(f.control || use ? "label" : "span", "label", label, !required && !use && h("span", "optional", " (optional)"));
  if (use || f.control) text.setAttribute("for", use?.id ?? id);
  if (use && f.control) f.control.setAttribute("aria-label", label);
  const hint = help && h("div", "help", help);
  if (hint && f.control) {
    hint.id = id + "h";
    f.control.setAttribute("aria-describedby", hint.id);
  }
  const el = h("div", `row${f.el.tagName === "LABEL" && f.el.classList.contains("switch") ? " inline" : ""}`, h("div", "head", use, text), hint, box);
  return { el, get: () => (required || !use || use.checked ? f.get() : undefined) };
}

/** What a page does for an entry of a key: asks the host for its things, and is told them by `fill`. */
export interface Lookup {
  ask(entry: string, text: string): void;
  /** Where the things the host tells go, by the entry's lookup key: every entry of that key, as the items of a list. */
  fills: Map<string, (options: ChoiceV[], search: boolean) => void>;
}

/** A key, typed, or picked among the things the host tells once the person turns to it, and again as they type where that narrows them (key_options). */
function lookupField(spec: Spec, init: unknown, name: string, look: Lookup): Field {
  const number = spec.k === "input" && spec.control === "number";
  const list = attrs(h("div", "choices"), { id: "k" + ++uid, role: "listbox" });
  const i = attrs(input("text", { autocomplete: "off", placeholder: "Choose or enter a key" }), {
    role: "combobox", "aria-autocomplete": "list", "aria-controls": list.id,
  });
  let choices: ChoiceV[] = [];
  let received = false;
  let selected: ChoiceV | undefined;
  let active = -1;
  let search = false;
  let timer: ReturnType<typeof setTimeout> | undefined;
  const set = (v: unknown) => {
    selected = choices.find((o) => same(o.value, v));
    i.value = selected?.title ?? (v == null ? "" : String(v));
  };
  set(init);
  const close = () => {
    list.hidden = true;
    active = -1;
    i.setAttribute("aria-expanded", "false");
    i.removeAttribute("aria-activedescendant");
  };
  close();
  const pick = (choice: ChoiceV) => {
    selected = choice;
    i.value = choice.title;
    close();
    i.dispatchEvent(new Event("change", { bubbles: true }));
  };
  const show = () => {
    close();
    if (document.activeElement !== i) return;
    const q = selected || search ? "" : i.value.toLowerCase();
    const matches = choices.filter((o) => o.title.toLowerCase().includes(q) || String(o.value).toLowerCase().includes(q));
    if (!matches.length) {
      if (received && !i.value) i.placeholder = "No choices available";
      return;
    }
    i.placeholder = "Choose or enter a key";
    list.replaceChildren(...matches.map((o, n) => {
      const row = attrs(h("div", "choice", o.title), { id: list.id + "-" + n, role: "option", title: String(o.value) });
      row.addEventListener("mousedown", (e) => e.preventDefault());
      row.addEventListener("click", () => pick(o));
      return row;
    }));
    list.hidden = false;
    i.setAttribute("aria-expanded", "true");
  };
  const before = look.fills.get(name);
  look.fills.set(name, (options, narrows) => {
    before?.(options, narrows);
    received = true;
    choices = options;
    search = narrows;
    show();
  });
  i.addEventListener("focus", () => {
    if (selected) i.select();
    look.ask(name, "");
  });
  i.addEventListener("blur", close);
  i.addEventListener("click", show);
  i.addEventListener("input", () => {
    selected = undefined;
    clearTimeout(timer);
    if (search) {
      close();
      timer = setTimeout(() => look.ask(name, i.value.trim()), 250);
    } else show();
  });
  i.addEventListener("keydown", (e) => {
    if (e.key === "ArrowDown" || e.key === "ArrowUp") {
      if (list.hidden) show();
      if (list.hidden) return;
      const n = list.childElementCount;
      active = e.key === "ArrowDown" ? (active + 1) % n : active <= 0 ? n - 1 : active - 1;
      for (const row of Array.from(list.children)) row.setAttribute("aria-selected", String(row === list.children[active]));
      const row = list.children[active];
      i.setAttribute("aria-activedescendant", row.id);
      row.scrollIntoView({ block: "nearest" });
    } else if (e.key === "Enter" && active >= 0) (list.children[active] as HTMLElement).click();
    else if (e.key === "Escape" && !list.hidden) close();
    else return;
    e.preventDefault();
    e.stopPropagation();
  });
  const get = () => selected ? selected.value : i.value === "" ? undefined : number ? Number(i.value) : i.value;
  return { el: h("div", "lookup", i, icon("chevron-down"), list), control: i, plain: true, get, set };
}

/** An entry of a form, by name, with its row and its field. */
export interface Entry {
  name: string;
  el: HTMLElement;
  get(): unknown;
  field: Field;
}

/** The entries of a form; `was` holds what was entered before, by entry name, and `look` asks for the things an entry of a key may be. */
export function entries(list: EntryFieldV[], was: Record<string, unknown>, title: string, look?: Lookup): { list: Entry[]; els: Kid[]; read(): Record<string, unknown> } {
  const fields = new Map<string, Entry>();
  for (const e of [...list].sort((a, b) => Number(!!a.parameters) - Number(!!b.parameters))) {
    const init = e.name in was ? was[e.name] : e.initial;
    const make = (spec: Spec | undefined, start: unknown) => field(spec ?? e.spec, start, e.required, look, e.placeholder);
    const f = e.parameters ? parameterField(e.parameters, fields.get(e.parameters.selector), init, make) : make(e.spec, init);
    const r = row(e.name ? e.label : e.label || title, e.help, f, e.required, init !== undefined);
    r.el.dataset.entry = e.name;
    fields.set(e.name, { name: e.name, el: r.el, get: r.get, field: f });
  }
  const rows = list.map((e) => fields.get(e.name)!);
  return { list: rows, els: rows.map((r) => r.el), read: () => Object.fromEntries(rows.map((r) => [r.name, r.get()])) };
}
