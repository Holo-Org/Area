import { parseText, type Reference } from './keyPath'

export type Lane = 'main' | 'then' | 'else'

export const MAX_NODES = 20
export const MAX_COMPARISONS = 10

export const KINDS = [
  'text',
  'long_text',
  'number',
  'boolean',
  'date',
  'datetime',
  'url',
  'choice',
  'file',
] as const
export type Kind = (typeof KINDS)[number] | 'unsupported'
export type Presence = 'always' | 'maybe'
export type RightSide = 'none' | 'same_kind' | 'unsupported'
export type Connective = 'all' | 'any'
export const CONNECTIVES: Connective[] = ['all', 'any']

export interface Step {
  id: string
  component: string
  settings: Record<string, string>
  labels?: Record<string, string>
}

export interface Comparison {
  keyPath: string
  comparison: string
  value: string
}

export interface Condition {
  id: string
  connective: Connective
  comparisons: Comparison[]
  then: Step[]
  else: Step[]
}

export interface Draft {
  trigger: Step
  reactions: Step[]
  condition: Condition | null
}

export interface OptionDef {
  value: string
  label: string
}

export interface ParamDef {
  id: string
  label: string
  kind: Kind
  required: boolean
  acceptsKeyPaths: boolean
  destination?: boolean
  options?: OptionDef[]
  lookedUp?: boolean
}

export interface KeyDef {
  id: string
  label: string
  kind: Kind
  presence: Presence
}

export interface ComparisonDef {
  id: string
  label: string
  kinds: Kind[]
  rightSide: RightSide
}

export interface ComponentDef {
  id: string
  service: string
  serviceName: string
  label: string
  description?: string
  params: ParamDef[]
  keys: KeyDef[]
}

export interface StepCatalogue {
  actions: ComponentDef[]
  reactions: ComponentDef[]
  comparisons: ComparisonDef[]
}

export interface Source {
  node: string
  title: string
  keys: KeyDef[]
}

type InParam = { param: string; label: string }
type InComparison = { comparison: number }

export type Issue =
  | { code: 'choose_action' }
  | { code: 'choose_reaction' }
  | { code: 'required'; param: string; label: string }
  | { code: 'not_connected'; service: string }
  | { code: 'both_branches_empty' }
  | ({ code: 'invalid_key_path' } & InParam)
  | ({ code: 'key_path_not_accepted' } & InParam)
  | ({ code: 'not_upstream' | 'unknown_key'; ref: string } & (InParam | InComparison))
  | ({ code: 'optional_not_allowed'; ref: string } & InParam)
  | { code: 'comparison_count'; count: number }
  | ({ code: 'left_side' | 'unknown_comparison' | 'comparison_kind' } & InComparison)
  | ({ code: 'empty_value' } & InComparison)
  | { code: 'too_many_nodes'; count: number }

export type Warning =
  | { code: 'maybe_strict'; param: string; label: string; ref: string; optional?: string }
  | { code: 'maybe_negative'; comparison: number }

export function isMissing(param: ParamDef, value: string | undefined): boolean {
  return param.required && (value ?? '').trim() === ''
}

function sourceOf(step: Step, defs: ComponentDef[], node: string): Source {
  const def = defs.find((candidate) => candidate.id === step.component)
  return { node, title: def?.label ?? '', keys: def?.keys ?? [] }
}

export function upstreamOf(draft: Draft, id: string, catalogue: StepCatalogue): Source[] {
  const names = nodeNames(draft)
  const name = (step: Step) => names.get(step.id) ?? ''
  const trigger = sourceOf(draft.trigger, catalogue.actions, 'trigger')
  if (id === draft.trigger.id) return []
  const before = (steps: Step[]) =>
    steps.map((step) => sourceOf(step, catalogue.reactions, name(step)))
  const main = draft.reactions.findIndex((step) => step.id === id)
  if (main >= 0) return [trigger, ...before(draft.reactions.slice(0, main))]
  const all = [trigger, ...before(draft.reactions)]
  const c = draft.condition
  if (!c || id === c.id) return all
  for (const branch of [c.then, c.else]) {
    const index = branch.findIndex((step) => step.id === id)
    if (index >= 0) return [...all, ...before(branch.slice(0, index))]
  }
  return all
}

function resolve(ref: Reference, sources: Source[]): KeyDef | 'not_upstream' | 'unknown_key' {
  const source = sources.find((candidate) => candidate.node === ref.node)
  if (!source) return 'not_upstream'
  return source.keys.find((key) => key.id === ref.key) ?? 'unknown_key'
}

export function nodeCount(draft: Draft): number {
  const c = draft.condition
  return 1 + draft.reactions.length + (c ? 1 + c.then.length + c.else.length : 0)
}

export function workflowIssues(draft: Draft): Issue[] {
  const count = nodeCount(draft)
  return count > MAX_NODES ? [{ code: 'too_many_nodes', count }] : []
}

export function idsOf(draft: Draft): string[] {
  const c = draft.condition
  return [draft.trigger, ...draft.reactions, ...(c ? [c, ...c.then, ...c.else] : [])].map(
    (item) => item.id,
  )
}

export function emptyDraft(newId: () => string): Draft {
  return { trigger: { id: newId(), component: '', settings: {} }, reactions: [], condition: null }
}

export function nodeNames(draft: Draft): Map<string, string> {
  const names = new Map<string, string>([[draft.trigger.id, 'trigger']])
  let n = 2
  for (const step of draft.reactions) names.set(step.id, `node_${n++}`)
  if (draft.condition) {
    names.set(draft.condition.id, 'condition')
    for (const branch of [draft.condition.then, draft.condition.else]) {
      branch.forEach((step, i) => names.set(step.id, `node_${n + i}`))
    }
  }
  return names
}

export function settingsCheck(
  step: Step,
  def: ComponentDef,
  sources: Source[],
): { issues: Issue[]; warnings: Warning[] } {
  const issues: Issue[] = []
  const warnings: Warning[] = []
  for (const param of def.params) {
    const where = { param: param.id, label: param.label }
    const parsed = parseText(step.settings[param.id] ?? '')
    if (!parsed.ok) {
      issues.push({ code: 'invalid_key_path', ...where })
      continue
    }
    if (parsed.references.length > 0 && (param.destination || !param.acceptsKeyPaths)) {
      issues.push({ code: 'key_path_not_accepted', ...where })
      continue
    }
    for (const ref of parsed.references) {
      if (ref.optional && param.required) {
        issues.push({ code: 'optional_not_allowed', ref: ref.text, ...where })
      }
      const key = resolve(ref, sources)
      if (typeof key === 'string') {
        issues.push({ code: key, ref: ref.text, ...where })
      } else if (key.presence === 'maybe' && !ref.optional) {
        warnings.push({
          code: 'maybe_strict',
          ref: ref.text,
          ...where,
          ...(param.required ? {} : { optional: `{{ ${ref.node}.${ref.key}? }}` }),
        })
      }
    }
  }
  return { issues, warnings }
}

export function issuesOf(
  step: Step,
  def: ComponentDef | undefined,
  kind: 'action' | 'reaction',
  connected: (service: string) => boolean,
  sources: Source[] = [],
): Issue[] {
  if (!def) return [{ code: kind === 'action' ? 'choose_action' : 'choose_reaction' }]
  const issues: Issue[] = []
  if (!connected(def.service)) issues.push({ code: 'not_connected', service: def.serviceName })
  for (const param of def.params) {
    if (isMissing(param, step.settings[param.id])) {
      issues.push({ code: 'required', param: param.id, label: param.label })
    }
  }
  return [...issues, ...settingsCheck(step, def, sources).issues]
}

export function warningsOf(step: Step, def: ComponentDef | undefined, sources: Source[]) {
  return def ? settingsCheck(step, def, sources).warnings : []
}

const TAKES_NO_EMPTY =
  /^text\.(contains|starts_with|ends_with|does_not_(contain|start_with|end_with))$/

export function comparisonCheck(
  condition: Condition,
  sources: Source[],
  comparisons: ComparisonDef[],
): { issues: Issue[]; warnings: Warning[] } {
  const issues: Issue[] = []
  const warnings: Warning[] = []
  const count = condition.comparisons.length
  if (count === 0 || count > MAX_COMPARISONS) issues.push({ code: 'comparison_count', count })
  condition.comparisons.forEach((comparison, index) => {
    const parsed = parseText(comparison.keyPath)
    const ref = parsed.ok && parsed.alone ? parsed.references[0]! : null
    if (!ref || ref.optional) {
      issues.push({ code: 'left_side', comparison: index })
      return
    }
    const key = resolve(ref, sources)
    if (typeof key === 'string') {
      issues.push({ code: key, ref: ref.text, comparison: index })
      return
    }
    const def = comparisons.find((candidate) => candidate.id === comparison.comparison)
    if (!def) {
      issues.push({ code: 'unknown_comparison', comparison: index })
      return
    }
    if (!def.kinds.includes(key.kind)) issues.push({ code: 'comparison_kind', comparison: index })
    if (TAKES_NO_EMPTY.test(def.id) && comparison.value === '') {
      issues.push({ code: 'empty_value', comparison: index })
    }
    if (key.presence === 'maybe' && def.id.startsWith('text.does_not_')) {
      warnings.push({ code: 'maybe_negative', comparison: index })
    }
  })
  return { issues, warnings }
}

export function conditionIssues(
  condition: Condition,
  sources: Source[] = [],
  comparisons: ComparisonDef[] = [],
): Issue[] {
  const branches: Issue[] =
    condition.then.length === 0 && condition.else.length === 0
      ? [{ code: 'both_branches_empty' }]
      : []
  return [...branches, ...comparisonCheck(condition, sources, comparisons).issues]
}

export function shownValue(step: Step, param: ParamDef): string {
  const value = step.settings[param.id] ?? ''
  return step.labels?.[param.id] ?? param.options?.find((o) => o.value === value)?.label ?? value
}

export function detailOf(step: Step, def: ComponentDef | undefined): string {
  const param = def?.params.find((p) => (step.settings[p.id] ?? '').trim() !== '')
  return param ? `${param.label}: ${shownValue(step, param)}` : ''
}

export function hasReaction(draft: Draft): boolean {
  const c = draft.condition
  return draft.reactions.length > 0 || (c !== null && c.then.length + c.else.length > 0)
}

export function blockingIssues(draft: Draft, catalogue: StepCatalogue): Issue[] {
  const anyService = () => true
  const steps = (lane: Step[]) =>
    lane.flatMap((step) =>
      issuesOf(
        step,
        catalogue.reactions.find((def) => def.id === step.component),
        'reaction',
        anyService,
        upstreamOf(draft, step.id, catalogue),
      ),
    )
  const c = draft.condition
  return [
    ...issuesOf(
      draft.trigger,
      catalogue.actions.find((def) => def.id === draft.trigger.component),
      'action',
      anyService,
    ),
    ...steps(draft.reactions),
    ...(c
      ? [
          ...conditionIssues(c, upstreamOf(draft, c.id, catalogue), catalogue.comparisons),
          ...steps(c.then),
          ...steps(c.else),
        ]
      : []),
    ...workflowIssues(draft),
  ]
}
