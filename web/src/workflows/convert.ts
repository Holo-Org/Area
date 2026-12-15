import type { NodeInput, WorkflowFieldsFragment, WorkflowInput } from '@/api/generated/graphql'
import type { Comparison, Draft, Step } from '@/builder/model'

type ServerNode = WorkflowFieldsFragment['trigger']

export interface Workflow {
  id: string
  name: string
  enabled: boolean
  draft: Draft
}

function nodeInput(step: Step): NodeInput {
  const settings = Object.entries(step.settings)
    .filter(([, value]) => value !== '')
    .map(([parameter, value]) => {
      const label = step.labels?.[parameter]
      return label === undefined ? { parameter, value } : { parameter, value, label }
    })
  return { component: step.component, settings }
}

function comparisonInput({ keyPath, comparison, value }: Comparison) {
  return { keyPath, comparison, value: comparison.startsWith('any.') ? null : value }
}

export function toInput(name: string, draft: Draft): WorkflowInput {
  const c = draft.condition
  return {
    name,
    trigger: nodeInput(draft.trigger),
    reactions: draft.reactions.map(nodeInput),
    condition: c
      ? {
          connective: c.connective === 'any' ? 'ANY' : 'ALL',
          comparisons: c.comparisons.map(comparisonInput),
          then: c.then.map(nodeInput),
          else: c.else.map(nodeInput),
        }
      : null,
  }
}

export function fromServer(workflow: WorkflowFieldsFragment): Workflow {
  let counter = 0
  const newId = () => `step-${++counter}`

  function step(node: ServerNode): Step {
    const settings: Record<string, string> = {}
    const labels: Record<string, string> = {}
    for (const { parameter, value, label } of node.settings) {
      settings[parameter] = value
      if (label !== null) labels[parameter] = label
    }
    return {
      id: newId(),
      component: node.component,
      settings,
      ...(Object.keys(labels).length ? { labels } : {}),
    }
  }

  const trigger = step(workflow.trigger)
  const lane = (branch: ServerNode['branch']) =>
    workflow.reactions.filter((node) => node.branch === branch).map(step)
  const reactions = lane(null)
  const c = workflow.condition
  const condition = c
    ? {
        id: newId(),
        connective: c.connective === 'ANY' ? ('any' as const) : ('all' as const),
        comparisons: c.comparisons.map(({ keyPath, comparison, value }) => ({
          keyPath,
          comparison,
          value: value ?? '',
        })),
        then: lane('THEN'),
        else: lane('ELSE'),
      }
    : null

  return {
    id: workflow.id,
    name: workflow.name,
    enabled: workflow.enabled,
    draft: { trigger, reactions, condition },
  }
}
