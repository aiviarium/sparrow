// FieldSpecs, their validation, and FieldSpecs from a facet's struct types (spec/ui.md section 4).
import { schema, T } from '@aiviarium/sparrow';
/** The kinds the fallback draws (spec/ui.md 4.2). Shells may add more. */
export const FIELD_KINDS = ['text', 'longtext', 'number', 'bytes', 'boolean', 'enum', 'secret', 'date', 'datetime', 'tags', 'json'];
/** "createdAt" → "Created at". */
export function titleOf(spec) {
    if (spec.title)
        return spec.title;
    const words = spec.key.replace(/[_-]+/g, ' ').replace(/([a-z0-9])([A-Z])/g, '$1 $2').trim().toLowerCase();
    return words.charAt(0).toUpperCase() + words.slice(1);
}
const empty = (v) => v === undefined || v === null || v === '' || (Array.isArray(v) && v.length === 0);
/** Problems by field key; an empty object when the value is fine. */
export function validate(fields, value) {
    const out = {};
    for (const f of fields) {
        if (f.readOnly)
            continue;
        const v = value[f.key];
        if (empty(v)) {
            if (f.required && f.kind !== 'boolean' && !(f.kind === 'secret' && f.stored))
                out[f.key] = 'Required.';
            continue;
        }
        if (typeof v === 'number') {
            if (Number.isNaN(v))
                out[f.key] = 'Not a number.';
            else if (f.min !== undefined && v < f.min)
                out[f.key] = `At least ${f.min}.`;
            else if (f.max !== undefined && v > f.max)
                out[f.key] = `At most ${f.max}.`;
            else if (f.step === 1 && !Number.isInteger(v))
                out[f.key] = 'A whole number.';
        }
        if (typeof v === 'string' && f.maxLength !== undefined && v.length > f.maxLength)
            out[f.key] = `At most ${f.maxLength} characters.`;
        if (v instanceof Date && Number.isNaN(v.getTime()))
            out[f.key] = 'Not a valid date and time.';
        if (v instanceof JsonText)
            out[f.key] = v.error;
    }
    return out;
}
/** What a json control holds while its text does not parse; validate() reports it. */
export class JsonText {
    text;
    error;
    constructor(text, error) {
        this.text = text;
        this.error = error;
    }
}
// ---------------------------------------------------------------------------------------------------------------
// From the schema
// ---------------------------------------------------------------------------------------------------------------
const ann = (a, k) => (a ? a[k] : undefined);
const text = (v) => (typeof v === 'string' ? v : undefined);
const num = (v) => typeof v === 'number' && Number.isFinite(v) ? v : typeof v === 'bigint' ? Number(v) : undefined;
const flag = (v) => (typeof v === 'boolean' ? v : undefined);
const TONES = ['neutral', 'info', 'ok', 'warn', 'danger'];
function resolve(facet, t, depth = 0) {
    const out = (kind, spec = {}) => ({ kind, optional: false, spec });
    if (depth > 16)
        return out('json');
    if (Array.isArray(t)) {
        if (t[0] === 2)
            return { ...resolve(facet, t[1], depth + 1), optional: true };
        if (t[0] === 0 && base(facet, t[1]) === T.string)
            return out('tags');
        return out('json');
    }
    switch (t) {
        case T.bool:
            return out('boolean');
        case T.int:
        case T.uint:
            return out('number', { step: 1, ...(t === T.uint ? { min: 0 } : {}) });
        case T.float32:
        case T.float64:
            return out('number');
        case T.string:
            return out('text');
        case T.timestamp:
            return out('datetime');
        case T.uuid:
            return out('text', { mono: true });
    }
    const def = facet.types.find((d) => d.id === t);
    if (def?.kind === 'alias')
        return resolve(facet, def.target, depth + 1);
    if (def?.kind === 'enum') {
        const prefix = `${def.name}.`;
        const options = def.values.flatMap((id) => {
            const s = facet.sigils.find((x) => x.id === id);
            if (!s)
                return [];
            const o = { value: s.name.length > prefix.length && s.name.startsWith(prefix) ? s.name.slice(prefix.length) : s.name };
            const label = text(ann(s.annotations, 'ui.label'));
            const tone = text(ann(s.annotations, 'ui.tone'));
            if (label)
                o.label = label;
            if (tone && TONES.includes(tone))
                o.tone = tone;
            return [o];
        });
        return out('enum', { options });
    }
    return out('json');
}
// The builtin a reference ends at through aliases, or undefined.
function base(facet, t) {
    for (let i = 0; i < 16; i++) {
        if (Array.isArray(t))
            return undefined;
        if (t <= 11)
            return t;
        const d = facet.types.find((x) => x.id === t);
        if (d?.kind !== 'alias')
            return undefined;
        t = d.target;
    }
    return undefined;
}
/**
 * FieldSpecs for a struct type of a facet, by name or ID (spec/ui.md 4.3): one per field that is not removed or
 * hidden, in tag order. Throws when the type is not a struct (or an alias of one).
 */
export function fieldsFor(facet, type) {
    let def = facet.types.find((d) => d.name === type || d.id === type);
    for (let i = 0; def?.kind === 'alias' && i < 16; i++) {
        const target = def.target;
        def = typeof target === 'number' ? facet.types.find((d) => d.id === target) : undefined;
    }
    if (def?.kind !== 'struct')
        throw new Error(`${facet.name}: ${String(type)} is not a struct type`);
    const fields = [...def.fields].sort((a, b) => a.tag - b.tag);
    const out = [];
    for (const f of fields) {
        const a = f.annotations;
        if (schema.isRemoved(f) || flag(ann(a, 'ui.hidden')))
            continue;
        const r = resolve(facet, f.type);
        let kind = r.kind;
        if (kind === 'text' && flag(ann(a, 'ui.multiline')))
            kind = 'longtext';
        if (kind === 'text' && flag(ann(a, 'ui.secret')))
            kind = 'secret';
        kind = text(ann(a, 'ui.kind')) ?? kind;
        const spec = { key: f.name, kind, ...r.spec };
        const optional = r.optional || schema.isOptional(f);
        if (!optional && kind !== 'boolean')
            spec.required = true;
        if ((f.flags & schema.FieldFlags.deprecated) !== 0 || flag(ann(a, 'ui.readOnly')))
            spec.readOnly = true;
        const set = (k, v) => {
            if (v !== undefined)
                spec[k] = v;
        };
        set('title', text(ann(a, 'ui.label')));
        set('help', text(ann(a, 'ui.help')));
        set('placeholder', text(ann(a, 'ui.placeholder')));
        set('maxLength', num(ann(a, 'ui.maxLength')));
        set('min', num(ann(a, 'ui.min')));
        set('max', num(ann(a, 'ui.max')));
        set('step', num(ann(a, 'ui.step')));
        set('unit', text(ann(a, 'ui.unit')));
        set('mono', flag(ann(a, 'ui.mono')));
        set('format', text(ann(a, 'ui.format')));
        out.push(spec);
    }
    return out;
}
//# sourceMappingURL=fields.js.map