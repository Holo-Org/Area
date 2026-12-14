import { beforeEach, describe, expect, it } from 'vitest'
import { emptyDraft, type Draft } from '@/builder/model'
import { sampleCatalogue } from '@/builder/sample'
import { createWorkflowStore, WORKFLOWS_STORAGE_KEY } from '@/workflows'

const catalogue = sampleCatalogue('en')

function draft(): Draft {
  let n = 0
  const d = emptyDraft(() => `step-${++n}`)
  d.trigger.component = 'github.review_requested'
  d.reactions.push({ id: 'step-9', component: 'todoist.create_task', settings: { content: 'x' } })
  return d
}

describe('the workflow store', () => {
  beforeEach(() => sessionStorage.clear())

  it('saves a workflow turned off, and keeps it in the tab', () => {
    const store = createWorkflowStore()
    const saved = store.add('Reviews', draft())
    expect(saved.enabled).toBe(false)
    expect(createWorkflowStore().find(saved.id)).toEqual(saved)
  })

  it('keeps the state when the workflow is edited', () => {
    const store = createWorkflowStore()
    const saved = store.add('Reviews', draft())
    store.setEnabled(saved.id, true)
    const updated = store.update(saved.id, 'Renamed', draft())
    expect(updated).toMatchObject({ name: 'Renamed', enabled: true })
    expect(store.update('nope', 'x', draft())).toBeUndefined()
  })

  it('runs and checks only a workflow that is on', () => {
    const store = createWorkflowStore()
    const { id } = store.add('Reviews', draft())
    expect(store.simulate(id, {}, catalogue)).toBeUndefined()
    expect(store.check(id)).toBe(false)
    expect(store.lastCheckedOf(id)).toBeUndefined()
    store.setEnabled(id, true)
    const first = store.simulate(id, { pr_title: 'a', pr_url: 'b' }, catalogue)
    const second = store.simulate(id, { pr_title: 'a', pr_url: 'b' }, catalogue)
    expect(store.runsOf(id)).toEqual([second, first])
    expect(store.lastCheckedOf(id)).toBe(second!.at)
    expect(store.check(id)).toBe(true)
  })

  it('drops the runs and checks of a deleted workflow', () => {
    const store = createWorkflowStore()
    const { id } = store.add('Reviews', draft())
    store.setEnabled(id, true)
    store.simulate(id, { pr_title: 'a', pr_url: 'b' }, catalogue)
    store.remove(id)
    expect(store.list.value).toEqual([])
    expect(store.runsOf(id)).toEqual([])
    expect(store.lastCheckedOf(id)).toBeUndefined()
  })

  it('reads what another tab of the store wrote, and ignores what it cannot read', () => {
    const store = createWorkflowStore()
    const other = createWorkflowStore()
    other.add('Reviews', draft())
    store.refresh()
    expect(store.list.value).toHaveLength(1)
    sessionStorage.setItem(WORKFLOWS_STORAGE_KEY, '[{"id":1},')
    store.refresh()
    expect(store.list.value).toEqual([])
  })
})
