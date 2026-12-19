import type { InjectionKey } from 'vue'
import type { OptionDef } from './model'

export type Lookup = (component: string, parameter: string, search: string) => Promise<OptionDef[]>

export const LOOKUP_KEY: InjectionKey<Lookup> = Symbol('lookup')

export const noLookup: Lookup = () => Promise.reject(new Error('no lookup is provided'))
