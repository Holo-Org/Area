import { parseText, type Reference } from '@/builder/keyPath'
import {
  nodeNames,
  type Comparison,
  type Condition,
  type Connective,
  type Draft,
  type Lane,
  type Step,
  type StepCatalogue,
} from '@/builder/model'

export type TriggerEvent = Record<string, string>
type Values = Record<string, Record<string, string>>
export type Branch = 'then' | 'else'

export interface ComparisonResult {
  comparison: Comparison
  actual: string | null
  holds: boolean
}

export type ReactionStatus = 'done' | 'skipped' | 'stopped' | 'failed' | 'notReached'

export type RunStep =
  | { kind: 'trigger'; component: string; event: TriggerEvent }
  | { kind: 'condition'; connective: Connective; results: ComparisonResult[]; holds: boolean }
  | {
      kind: 'reaction'
      node: string
      component: string
      lane: Lane
      status: ReactionStatus
      settings: Record<string, string>
      missing?: string
    }

export type RunReason =
  | { kind: 'missing'; node: string; reference: string }
  | { kind: 'failed'; node: string; component: string }

export type Outcome = 'completed' | 'stopped' | 'failed'

export interface Run {
  id: string
  workflowId: string
  at: string
  outcome: Outcome
  branch: Branch | null
  reason?: RunReason
  steps: RunStep[]
}

export interface SimulateOptions {
  failAt?: string
}

export type Rendered = { ok: true; text: string } | { ok: false; missing: Reference }

export function render(text: string, values: Values): Rendered {
  const parsed = parseText(text)
  if (!parsed.ok) return { ok: true, text }
  let result = ''
  let from = 0
  for (const ref of parsed.references) {
    const value = values[ref.node]?.[ref.key]
    if (value === undefined && !ref.optional) return { ok: false, missing: ref }
    const at = text.indexOf(ref.text, from)
    result += text.slice(from, at) + (value ?? '')
    from = at + ref.text.length
  }
  return { ok: true, text: result + text.slice(from) }
}

function valueAt(keyPath: string, values: Values): string | null {
  const parsed = parseText(keyPath)
  const ref = parsed.ok && parsed.alone ? parsed.references[0]! : null
  return (ref && values[ref.node]?.[ref.key]) ?? null
}

const TEXT: Record<string, (actual: string, expected: string) => boolean> = {
  'text.equals': (actual, expected) => actual === expected,
  'text.contains': (actual, expected) => actual.includes(expected),
  'text.starts_with': (actual, expected) => actual.startsWith(expected),
  'text.ends_with': (actual, expected) => actual.endsWith(expected),
}

const NEGATION: Record<string, string> = {
  'text.does_not_equal': 'text.equals',
  'text.does_not_contain': 'text.contains',
  'text.does_not_start_with': 'text.starts_with',
  'text.does_not_end_with': 'text.ends_with',
}

export function comparisonHolds(comparison: Comparison, actual: string | null): boolean {
  const id = comparison.comparison
  if (id === 'any.is_present') return actual !== null
  if (id === 'any.is_absent') return actual === null
  const negated = NEGATION[id]
  if (actual === null) return negated !== undefined
  const test = TEXT[negated ?? id]
  if (!test) return false
  const holds = test(actual.toLowerCase(), comparison.value.toLowerCase())
  return negated ? !holds : holds
}

export function evaluateCondition(condition: Condition, values: Values) {
  const results = condition.comparisons.map((comparison) => {
    const actual = valueAt(comparison.keyPath, values)
    return { comparison, actual, holds: comparisonHolds(comparison, actual) }
  })
  const holds =
    condition.connective === 'all'
      ? results.every((result) => result.holds)
      : results.some((result) => result.holds)
  return { results, holds }
}

function sampleOutputs(step: Step, node: string, runId: string, catalogue: StepCatalogue) {
  const keys = catalogue.reactions.find((def) => def.id === step.component)?.keys ?? []
  const samples: Record<string, string> = {
    message_url: `https://discord.com/channels/area/${runId}/${node}`,
    task_url: `https://app.todoist.com/app/task/${runId}-${node}`,
  }
  return Object.fromEntries(keys.map((key) => [key.id, samples[key.id] ?? '']))
}

export function simulateRun(
  workflowId: string,
  draft: Draft,
  event: TriggerEvent,
  catalogue: StepCatalogue,
  at: Date,
  id: string,
  options: SimulateOptions = {},
): Run {
  const names = nodeNames(draft)
  const values: Values = { trigger: event }
  const steps: RunStep[] = [{ kind: 'trigger', component: draft.trigger.component, event }]
  let reason: RunReason | undefined

  function run(step: Step, lane: Lane, taken: boolean): RunStep {
    const node = names.get(step.id) ?? ''
    const base = { kind: 'reaction' as const, node, component: step.component, lane }
    if (!taken) return { ...base, status: 'skipped', settings: {} }
    if (reason) return { ...base, status: 'notReached', settings: {} }
    const settings: Record<string, string> = {}
    for (const [param, text] of Object.entries(step.settings)) {
      const rendered = render(text, values)
      if (!rendered.ok) {
        reason = { kind: 'missing', node, reference: rendered.missing.text }
        return { ...base, status: 'stopped', settings: {}, missing: rendered.missing.text }
      }
      settings[param] = rendered.text
    }
    if (step.id === options.failAt) {
      reason = { kind: 'failed', node, component: step.component }
      return { ...base, status: 'failed', settings }
    }
    values[node] = sampleOutputs(step, node, id, catalogue)
    return { ...base, status: 'done', settings }
  }

  steps.push(...draft.reactions.map((step) => run(step, 'main', true)))

  let branch: Branch | null = null
  const c = draft.condition
  if (c) {
    if (reason) {
      steps.push({ kind: 'condition', connective: c.connective, results: [], holds: false })
    } else {
      const { results, holds } = evaluateCondition(c, values)
      steps.push({ kind: 'condition', connective: c.connective, results, holds })
      branch = holds ? 'then' : 'else'
    }
    steps.push(...c.then.map((step) => run(step, 'then', branch !== 'else')))
    steps.push(...c.else.map((step) => run(step, 'else', branch !== 'then')))
  }

  return {
    id,
    workflowId,
    at: at.toISOString(),
    outcome: reason?.kind === 'failed' ? 'failed' : reason ? 'stopped' : 'completed',
    branch,
    ...(reason ? { reason } : {}),
    steps,
  }
}
