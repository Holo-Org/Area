import { useI18n } from 'vue-i18n'
import { nodeNames, type Draft, type Step, type StepCatalogue } from '@/builder/model'
import type { WorkflowError } from '.'

const PATH = /^(name|workflow|trigger|condition|(reactions|then|else)\[(\d+)\])(?:\.(.+))?$/
const COMPARISON = /^comparisons\[(\d+)\]$/

export interface Place {
  step: Step | null
  node: string | null
  param: string | null
  comparison: number | null
}

export function placeOf(path: string, draft: Draft): Place | null {
  const match = PATH.exec(path)
  if (!match) return null
  const [, head, lane, index, rest] = match
  const names = nodeNames(draft)
  let step: Step | undefined
  if (head === 'trigger') step = draft.trigger
  else if (lane === 'reactions') step = draft.reactions[Number(index)]
  else if (lane === 'then' || lane === 'else') step = draft.condition?.[lane][Number(index)]
  const node =
    head === 'condition'
      ? 'condition'
      : step
        ? (names.get(step.id) ?? null)
        : head === 'name' || head === 'workflow'
          ? null
          : head!
  const comparison = rest ? COMPARISON.exec(rest) : null
  return {
    step: step ?? null,
    node,
    param: rest && !comparison ? rest : null,
    comparison: comparison ? Number(comparison[1]) : null,
  }
}

export function useWorkflowErrorText() {
  const { t, te } = useI18n()

  function paramLabel(place: Place | null, catalogue: StepCatalogue): string {
    if (!place?.param) return ''
    const defs = [...catalogue.actions, ...catalogue.reactions]
    const def = defs.find((candidate) => candidate.id === place.step?.component)
    return def?.params.find((p) => p.id === place.param)?.label ?? place.param
  }

  return (error: WorkflowError, draft: Draft, catalogue: StepCatalogue): string => {
    const key = `workflows.serverErrors.${error.code}`
    const place = placeOf(error.path, draft)
    const param = paramLabel(place, catalogue)
    const text = te(key) ? t(key) : error.message
    if (!place?.node) return text
    if (place.comparison !== null) {
      return t('workflows.serverErrors.atComparison', {
        node: place.node,
        position: place.comparison + 1,
        text,
      })
    }
    if (param) return t('workflows.serverErrors.atParam', { node: place.node, param, text })
    return t('workflows.serverErrors.at', { node: place.node, text })
  }
}
