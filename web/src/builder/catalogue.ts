import type { CatalogueQuery } from '@/api/generated/graphql'
import { KINDS, type ComponentDef, type Kind, type RightSide, type StepCatalogue } from './model'

type ServerCatalogue = CatalogueQuery['catalogue']
type ServerService = ServerCatalogue['services'][number]
type ServerComponent = ServerService['actions'][number] | ServerService['reactions'][number]

const KNOWN = new Set<string>(KINDS)
const RIGHT_SIDES: Record<string, RightSide> = { NONE: 'none', SAME_KIND: 'same_kind' }

export function kindOf(kind: string): Kind {
  const lower = kind.toLowerCase()
  return KNOWN.has(lower) ? (lower as Kind) : 'unsupported'
}

function componentOf(service: ServerService, component: ServerComponent): ComponentDef {
  return {
    id: component.id,
    service: service.id,
    serviceName: service.name,
    label: `${service.name} · ${component.name}`,
    description: component.description,
    params: component.parameters.map((param) => ({
      id: param.id,
      label: param.label,
      kind: kindOf(param.kind),
      required: param.required,
      acceptsKeyPaths: param.acceptsKeyPaths,
      destination: param.destination,
      options: param.options.map(({ value, label }) => ({ value, label })),
      lookedUp: param.lookedUp,
    })),
    keys: component.keys.map((key) => ({
      id: key.id,
      label: key.label,
      kind: kindOf(key.kind),
      presence: key.presence === 'MAYBE' ? 'maybe' : 'always',
    })),
  }
}

export function toStepCatalogue(catalogue: ServerCatalogue): StepCatalogue {
  return {
    actions: catalogue.services.flatMap((s) => s.actions.map((a) => componentOf(s, a))),
    reactions: catalogue.services.flatMap((s) => s.reactions.map((r) => componentOf(s, r))),
    comparisons: catalogue.comparisons.map((comparison) => ({
      id: comparison.id,
      label: comparison.label,
      kinds: comparison.kinds.map(kindOf),
      rightSide: RIGHT_SIDES[comparison.rightSide] ?? 'unsupported',
    })),
  }
}

export const EMPTY_CATALOGUE: StepCatalogue = { actions: [], reactions: [], comparisons: [] }
