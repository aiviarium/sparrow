export interface ParameterPlan<T> {
  selector: string
  fixed?: string
  alternatives: { facet: string; schema: T; tags: [string, string | undefined][] }[]
}
interface Field { el: HTMLElement; get(): unknown }
export function parameterField<T>(plan: ParameterPlan<T>, source: Field | undefined, initial: unknown, make: (schema: T | undefined, start: unknown) => Field): Field
