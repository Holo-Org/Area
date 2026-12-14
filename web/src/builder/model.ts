// The builder's draft: a trigger, the reactions that follow it, and at most one
// condition, which ends the list in two branches that never meet. It mirrors the
// server's workflow model (server/workflow), plus an id per step so that a card
// keeps its place while the list changes around it.

export type Lane = 'main' | 'then' | 'else'

export interface Step {
  id: string
  /** The identifier of an Action or REAction, or '' while none is chosen. */
  component: string
  /** What the owner typed, by parameter identifier. */
  settings: Record<string, string>
}

export interface Condition {
  id: string
  then: Step[]
  else: Step[]
}

export interface Draft {
  trigger: Step
  reactions: Step[]
  condition: Condition | null
}

export interface ParamDef {
  id: string
  label: string
  required: boolean
  long?: boolean
}

/** An Action or a REAction, as the catalogue describes it. */
export interface ComponentDef {
  id: string
  service: string
  serviceName: string
  label: string
  params: ParamDef[]
}

export interface StepCatalogue {
  actions: ComponentDef[]
  reactions: ComponentDef[]
}

export type Issue =
  | { code: 'choose_action' }
  | { code: 'choose_reaction' }
  | { code: 'required'; param: string; label: string }
  | { code: 'not_connected'; service: string }
  | { code: 'both_branches_empty' }

export function isMissing(param: ParamDef, value: string | undefined): boolean {
  return param.required && (value ?? '').trim() === ''
}

export function emptyDraft(newId: () => string): Draft {
  return { trigger: { id: newId(), component: '', settings: {} }, reactions: [], condition: null }
}

/**
 * The name of each node in a key path: "trigger", then "node_2" for the first
 * reaction after it, "node_3" for the next. A condition is not numbered, so the
 * reactions of a branch carry on after those before it, and the two branches
 * number from the same place, as the server does.
 */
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

/** What is left to fix on a step before the workflow can be saved. */
export function issuesOf(
  step: Step,
  def: ComponentDef | undefined,
  kind: 'action' | 'reaction',
  connected: (service: string) => boolean,
): Issue[] {
  if (!def) return [{ code: kind === 'action' ? 'choose_action' : 'choose_reaction' }]
  const issues: Issue[] = []
  if (!connected(def.service)) issues.push({ code: 'not_connected', service: def.serviceName })
  for (const param of def.params) {
    if (isMissing(param, step.settings[param.id])) {
      issues.push({ code: 'required', param: param.id, label: param.label })
    }
  }
  return issues
}

export function conditionIssues(condition: Condition): Issue[] {
  return condition.then.length === 0 && condition.else.length === 0
    ? [{ code: 'both_branches_empty' }]
    : []
}

/** The first parameter that has a value, as "Label: value", for a closed card. */
export function detailOf(step: Step, def: ComponentDef | undefined): string {
  const param = def?.params.find((p) => (step.settings[p.id] ?? '').trim() !== '')
  return param ? `${param.label}: ${step.settings[param.id]}` : ''
}

export function hasReaction(draft: Draft): boolean {
  const c = draft.condition
  return draft.reactions.length > 0 || (c !== null && c.then.length + c.else.length > 0)
}
