import { describe, expect, it } from 'vitest'
import type { Comparison, Draft } from '@/builder/model'
import { testCatalogue as sampleCatalogue } from './catalogue'
import { comparisonHolds, render, simulateRun } from '@/workflows/runs'

const catalogue = sampleCatalogue('en')
const at = new Date('2026-12-14T10:00:00Z')

const holds = (comparison: string, actual: string | null, value = '') =>
  comparisonHolds({ keyPath: '{{ trigger.pr_title }}', comparison, value } as Comparison, actual)

describe('comparisons', () => {
  it('ignore case', () => {
    expect(holds('text.equals', 'Fix THE login', 'fix the LOGIN')).toBe(true)
    expect(holds('text.contains', 'Fix the login', 'LOGIN')).toBe(true)
    expect(holds('text.starts_with', 'Fix the login', 'fix')).toBe(true)
    expect(holds('text.ends_with', 'Fix the login', 'Login')).toBe(true)
    expect(holds('text.does_not_contain', 'Fix the login', 'LOGIN')).toBe(false)
  })

  it('let equals compare with an empty value', () => {
    expect(holds('text.equals', '', '')).toBe(true)
    expect(holds('text.does_not_equal', 'x', '')).toBe(true)
  })

  it('hold on a missing value only for “does not” and “is absent”', () => {
    for (const id of ['equals', 'contains', 'starts_with', 'ends_with']) {
      expect(holds(`text.${id}`, null, 'a')).toBe(false)
    }
    for (const id of ['does_not_equal', 'does_not_contain', 'does_not_start_with']) {
      expect(holds(`text.${id}`, null, 'a')).toBe(true)
    }
    expect(holds('text.does_not_end_with', null, 'a')).toBe(true)
    expect(holds('any.is_absent', null)).toBe(true)
    expect(holds('any.is_present', null)).toBe(false)
    expect(holds('any.is_present', '')).toBe(true)
  })
})

describe('rendering a value', () => {
  const values = { trigger: { pr_title: 'Fix' } }

  it('replaces each key path, and leaves an optional one empty', () => {
    expect(render('PR {{ trigger.pr_title }}{{ trigger.requested_reviewer? }}!', values)).toEqual({
      ok: true,
      text: 'PR Fix!',
    })
  })

  it('puts a value in as it is, whatever characters it holds', () => {
    const odd = { trigger: { pr_title: 'Cost $& and $$5 {{ trigger.pr_url }}', pr_url: 'U' } }
    expect(render('See {{ trigger.pr_title }} / {{ trigger.pr_url }}', odd)).toEqual({
      ok: true,
      text: 'See Cost $& and $$5 {{ trigger.pr_url }} / U',
    })
  })

  it('stops at the first value that is missing', () => {
    expect(render('{{ trigger.requested_reviewer }}', values)).toMatchObject({
      ok: false,
      missing: { text: '{{ trigger.requested_reviewer }}' },
    })
  })
})

function draft(): Draft {
  return {
    trigger: { id: 't', component: 'github.review_requested', settings: { repository: 'o/r' } },
    reactions: [
      {
        id: 'a',
        component: 'todoist.create_task',
        settings: { content: 'Review {{ trigger.pr_title }}' },
      },
    ],
    condition: {
      id: 'c',
      connective: 'any',
      comparisons: [
        { keyPath: '{{ trigger.requested_reviewer }}', comparison: 'text.equals', value: 'ADA' },
        { keyPath: '{{ trigger.pr_title }}', comparison: 'text.contains', value: 'urgent' },
      ],
      then: [
        {
          id: 'b',
          component: 'discord.post_message',
          settings: { channel: 'reviews', message: 'See {{ node_2.task_url }}' },
        },
      ],
      else: [{ id: 'd', component: 'todoist.create_task', settings: { content: 'Later' } }],
    },
  }
}

describe('a simulated run', () => {
  const event = { requested_reviewer: 'ada', pr_title: 'Fix', pr_url: 'https://x' }

  it('runs the main steps, then the branch the condition chose', () => {
    const run = simulateRun('w', draft(), event, catalogue, at, 'r1')
    expect(run).toMatchObject({ outcome: 'completed', branch: 'then', at: at.toISOString() })
    const reactions = run.steps.filter((step) => step.kind === 'reaction')
    expect(reactions.map((s) => [s.node, s.lane, s.status])).toEqual([
      ['node_2', 'main', 'done'],
      ['node_3', 'then', 'done'],
      ['node_3', 'else', 'skipped'],
    ])
    expect(reactions[1]).toMatchObject({
      settings: { message: 'See https://app.todoist.com/app/task/r1-node_2' },
    })
    const condition = run.steps.find((step) => step.kind === 'condition')
    expect(condition).toMatchObject({
      holds: true,
      results: [
        { actual: 'ada', holds: true },
        { actual: 'Fix', holds: false },
      ],
    })
  })

  it('takes “Otherwise” when no comparison holds', () => {
    const run = simulateRun('w', draft(), { pr_title: 'Fix', pr_url: 'x' }, catalogue, at, 'r2')
    expect(run).toMatchObject({ outcome: 'completed', branch: 'else' })
  })

  it('stops where a value is missing, and reaches nothing after', () => {
    const d = draft()
    d.reactions[0]!.settings.content = '{{ trigger.requested_reviewer }}'
    const run = simulateRun('w', d, { pr_title: 'Fix', pr_url: 'x' }, catalogue, at, 'r3')
    expect(run).toMatchObject({
      outcome: 'stopped',
      branch: null,
      reason: { kind: 'missing', node: 'node_2', reference: '{{ trigger.requested_reviewer }}' },
    })
    const statuses = run.steps.flatMap((s) => (s.kind === 'reaction' ? [s.status] : []))
    expect(statuses).toEqual(['stopped', 'notReached', 'notReached'])
    expect(run.steps.find((s) => s.kind === 'condition')).toMatchObject({ results: [] })
  })

  it('fails where a service returns an error, unlike a stop', () => {
    const run = simulateRun('w', draft(), event, catalogue, at, 'r4', { failAt: 'b' })
    expect(run).toMatchObject({
      outcome: 'failed',
      branch: 'then',
      reason: { kind: 'failed', node: 'node_3', component: 'discord.post_message' },
    })
  })
})
