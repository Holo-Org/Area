import { describe, expect, it } from 'vitest'
import {
  conditionIssues,
  detailOf,
  hasReaction,
  issuesOf,
  nodeNames,
  type ComponentDef,
} from '@/builder/model'
import { useBuilder } from '@/builder/useBuilder'
import { testCatalogue as sampleCatalogue } from './catalogue'

const discord = sampleCatalogue('en').reactions[0] as ComponentDef
const github = sampleCatalogue('en').actions[0] as ComponentDef
const connected = (service: string) => service === 'github'
const comparisons = sampleCatalogue('en').comparisons
const sources = [{ node: 'trigger', title: github.label, keys: github.keys }]

describe('nodeNames', () => {
  it('names the trigger, then each reaction from node_2', () => {
    const b = useBuilder()
    const first = b.addReaction('main', 0)
    const second = b.addReaction('main', 1)
    const names = nodeNames(b.draft.value)
    expect(names.get(b.draft.value.trigger.id)).toBe('trigger')
    expect(names.get(first.id)).toBe('node_2')
    expect(names.get(second.id)).toBe('node_3')
  })

  it('does not number a condition, and numbers both branches from the same place', () => {
    const b = useBuilder()
    b.addReaction('main', 0)
    const condition = b.addCondition()
    const yes = [b.addReaction('then', 0), b.addReaction('then', 1)]
    const no = [b.addReaction('else', 0)]
    const names = nodeNames(b.draft.value)
    expect(names.get(condition)).toBe('condition')
    expect(yes.map((s) => names.get(s.id))).toEqual(['node_3', 'node_4'])
    expect(no.map((s) => names.get(s.id))).toEqual(['node_3'])
  })

  it('renumbers when a step is added between two others', () => {
    const b = useBuilder()
    const first = b.addReaction('main', 0)
    const last = b.addReaction('main', 1)
    const between = b.addReaction('main', 1)
    const names = nodeNames(b.draft.value)
    expect([first, between, last].map((s) => names.get(s.id))).toEqual([
      'node_2',
      'node_3',
      'node_4',
    ])
  })
})

describe('issuesOf', () => {
  const step = { id: 's', component: discord.id, settings: {} as Record<string, string> }

  it('asks for a component first', () => {
    expect(issuesOf({ ...step, component: '' }, undefined, 'action', connected)).toEqual([
      { code: 'choose_action' },
    ])
    expect(issuesOf({ ...step, component: '' }, undefined, 'reaction', connected)).toEqual([
      { code: 'choose_reaction' },
    ])
  })

  it('lists the service that is not connected and each required parameter left empty', () => {
    expect(issuesOf(step, discord, 'reaction', connected)).toEqual([
      { code: 'not_connected', service: 'Discord' },
      { code: 'required', param: 'channel', label: 'Channel' },
      { code: 'required', param: 'message', label: 'Message' },
    ])
  })

  it('treats a blank value as empty, and leaves optional parameters alone', () => {
    const filled = { ...step, settings: { channel: '   ', message: 'Hi' } }
    expect(issuesOf(filled, discord, 'reaction', () => true)).toEqual([
      { code: 'required', param: 'channel', label: 'Channel' },
    ])
  })

  it('is clear once everything is set up', () => {
    const ok = { ...step, component: github.id, settings: { repository: 'Holo-Org/Area' } }
    expect(issuesOf(ok, github, 'action', connected)).toEqual([])
  })
})

describe('detailOf', () => {
  it('shows the first parameter that has a value', () => {
    const step = { id: 's', component: discord.id, settings: { message: 'Hello' } }
    expect(detailOf(step, discord)).toBe('Message: Hello')
    expect(detailOf({ ...step, settings: {} }, discord)).toBe('')
  })
})

describe('the draft', () => {
  it('holds at most one condition', () => {
    const b = useBuilder()
    b.addCondition()
    expect(() => b.addCondition()).toThrow()
  })

  it('refuses a branch that has no condition', () => {
    expect(() => useBuilder().addReaction('then', 0)).toThrow()
  })

  it('clears what was typed when another component is chosen', () => {
    const b = useBuilder()
    const step = b.addReaction('main', 0)
    b.setComponent(step.id, discord.id)
    b.setSetting(step.id, 'channel', '#reviews')
    b.setComponent(step.id, discord.id)
    expect(b.find(step.id)?.settings).toEqual({ channel: '#reviews' })
    b.setComponent(step.id, 'todoist.create_task')
    expect(b.find(step.id)?.settings).toEqual({})
  })

  it('moves the "if true" steps to the main list when the condition goes, and drops the rest', () => {
    const b = useBuilder()
    const before = b.addReaction('main', 0)
    b.addCondition()
    const yes = b.addReaction('then', 0)
    b.addReaction('else', 0)
    b.addReaction('else', 1)

    expect(b.removeCondition()).toEqual({ moved: 1, dropped: 2 })
    expect(b.draft.value.condition).toBeNull()
    expect(b.draft.value.reactions.map((s) => s.id)).toEqual([before.id, yes.id])
  })

  it('removes a step wherever it is', () => {
    const b = useBuilder()
    b.addCondition()
    const yes = b.addReaction('then', 0)
    b.removeReaction(yes.id)
    expect(b.draft.value.condition?.then).toEqual([])
  })

  it('needs a reaction somewhere, and a condition needs one in a branch', () => {
    const b = useBuilder()
    expect(hasReaction(b.draft.value)).toBe(false)
    b.addCondition({ keyPath: '{{ trigger.pr_title }}', comparison: 'text.equals', value: '' })
    expect(hasReaction(b.draft.value)).toBe(false)
    expect(conditionIssues(b.draft.value.condition!, sources, comparisons)).toEqual([
      { code: 'both_branches_empty' },
    ])
    b.addReaction('else', 0)
    expect(hasReaction(b.draft.value)).toBe(true)
    expect(conditionIssues(b.draft.value.condition!, sources, comparisons)).toEqual([])
  })
})
