interface ParameterValue { tag?: string; fields?: [string, ParameterValue][]; list?: ParameterValue; map?: ParameterValue }
export interface ParameterPlan<T> {
  selector: string
  variants?: boolean
  fixed?: string
  alternatives: { facet: string; schema: T; tags: [string, ParameterValue][] }[]
}
interface Field { el: HTMLElement; get(): unknown }
export function parameterField<T>(plan: ParameterPlan<T>, source: Field | undefined, initial: unknown, make: (schema: T | undefined, start: unknown) => Field): Field
