import { beforeEach, describe, expect, it } from 'vitest'
import { emptyDraft, type Draft } from '@/builder/model'
import { ApiError } from '@/api'
import { ACCOUNT_STORAGE_KEY, createAppSession, SESSION_STORAGE_KEY } from '@/session'
import { createWorkflowStore, PAGE_SIZE } from '@/workflows'
import { fromServer, toInput } from '@/workflows/convert'
import { placeOf } from '@/workflows/useWorkflowErrorText'
import { fakeServer } from './fakeServer'

const EMAIL = 'ada@example.com'

function draft(): Draft {
  let n = 0
  const d = emptyDraft(() => `step-${++n}`)
  d.trigger.component = 'github.review_requested'
  d.trigger.settings = { repository: 'holo/area' }
  d.reactions.push({ id: 'step-9', component: 'todoist.create_task', settings: { content: 'x' } })
  return d
}

function branched(): Draft {
  return {
    trigger: { id: 'step-1', component: 'github.review_requested', settings: { repository: 'a' } },
    reactions: [
      {
        id: 'step-2',
        component: 'todoist.create_task',
        settings: { content: 'x', description: '' },
      },
    ],
    condition: {
      id: 'step-3',
      connective: 'any',
      comparisons: [
        { keyPath: '{{ trigger.pr_title }}', comparison: 'text.contains', value: 'urgent' },
        { keyPath: '{{ trigger.pr_url }}', comparison: 'any.is_present', value: '' },
      ],
      then: [
        {
          id: 'step-4',
          component: 'discord.post_message',
          settings: { channel: '42', message: 'hi' },
          labels: { channel: '#reviews' },
        },
      ],
      else: [{ id: 'step-5', component: 'todoist.create_task', settings: { content: 'y' } }],
    },
  }
}

function setUp() {
  const server = fakeServer()
  const account = server.add('ada', EMAIL, 'a long enough password')
  sessionStorage.setItem(SESSION_STORAGE_KEY, server.open(account))
  sessionStorage.setItem(
    ACCOUNT_STORAGE_KEY,
    JSON.stringify({ username: 'ada', email: EMAIL, emailConfirmed: true }),
  )
  const session = createAppSession(server.connect)
  return { server, session, store: createWorkflowStore(session) }
}

describe('the conversion between the builder and the server', () => {
  it('sends the branches apart, drops empty settings and keeps the labels', () => {
    const input = toInput('Reviews', branched())
    expect(input.reactions).toEqual([
      { component: 'todoist.create_task', settings: [{ parameter: 'content', value: 'x' }] },
    ])
    expect(input.condition).toMatchObject({
      connective: 'ANY',
      comparisons: [
        { keyPath: '{{ trigger.pr_title }}', comparison: 'text.contains', value: 'urgent' },
        { keyPath: '{{ trigger.pr_url }}', comparison: 'any.is_present', value: null },
      ],
      then: [
        {
          component: 'discord.post_message',
          settings: [
            { parameter: 'channel', value: '42', label: '#reviews' },
            { parameter: 'message', value: 'hi' },
          ],
        },
      ],
      else: [{ component: 'todoist.create_task' }],
    })
  })

  it('reads back what it sent', async () => {
    const { store } = setUp()
    const outcome = await store.create('Reviews', branched())
    const id = outcome.kind === 'saved' ? outcome.workflow.id : ''
    const expected = branched()
    delete expected.reactions[0]!.settings.description
    expect((await store.get(id))?.draft).toEqual(expected)
  })

  it('keeps the component of each step for a list', async () => {
    const { store } = setUp()
    expect(await store.create('Reviews', branched())).toMatchObject({
      workflow: {
        trigger: 'github.review_requested',
        reactions: ['todoist.create_task'],
        condition: {
          connective: 'any',
          then: ['discord.post_message'],
          else: ['todoist.create_task'],
        },
        lastRun: null,
      },
    })
  })

  it('numbers the steps the same way each time it reads a workflow', () => {
    const server = fakeServer()
    server.add('ada', EMAIL, 'a long enough password')
    server.addWorkflow(EMAIL, toInput('Reviews', branched()))
    const [stored] = server.workflowsOf(EMAIL)
    expect(fromServer(stored!).draft).toEqual(fromServer(stored!).draft)
    expect(fromServer(stored!).draft.condition?.then[0]?.id).toBe('step-4')
  })
})

describe('the workflow store', () => {
  beforeEach(() => sessionStorage.clear())

  it('saves a workflow turned off, and lists it', async () => {
    const { store } = setUp()
    expect(store.state.value).toBe('idle')
    const outcome = await store.create('Reviews', draft())
    expect(outcome).toMatchObject({ kind: 'saved', workflow: { name: 'Reviews', enabled: false } })
    await store.load()
    expect(store.state.value).toBe('ready')
    expect(store.list.value.map((w) => w.name)).toEqual(['Reviews'])
  })

  it('lists the account’s workflows a page at a time', async () => {
    const { server, store } = setUp()
    for (let i = 0; i < PAGE_SIZE + 3; i++) server.addWorkflow(EMAIL, toInput(`W${i}`, draft()))
    await store.load()
    expect(store.state.value).toBe('ready')
    expect(store.list.value).toHaveLength(PAGE_SIZE + 3)
    expect(server.calls.filter((c) => c.operation === 'Workflows')).toHaveLength(2)
  })

  it('returns the server’s rules when it refuses a workflow', async () => {
    const { server, store } = setUp()
    server.refuseNext([{ code: 'LABEL_REQUIRED', path: 'reactions[0].channel', message: 'x' }])
    expect(await store.create('Reviews', draft())).toEqual({
      kind: 'invalid',
      errors: [{ code: 'LABEL_REQUIRED', path: 'reactions[0].channel', message: 'x' }],
    })
    expect(store.list.value).toEqual([])
  })

  it('updates a workflow, and says when it is gone', async () => {
    const { server, store } = setUp()
    const id = server.addWorkflow(EMAIL, toInput('Reviews', draft()))
    expect(await store.update(id, 'Renamed', draft())).toMatchObject({
      kind: 'saved',
      workflow: { id, name: 'Renamed' },
    })
    server.dropWorkflow(id)
    expect(await store.update(id, 'Again', draft())).toEqual({ kind: 'notFound' })
    expect(store.find(id)).toBeUndefined()
  })

  it('gets one workflow, or nothing for an id the account does not own', async () => {
    const { server, store } = setUp()
    const id = server.addWorkflow(EMAIL, toInput('Reviews', draft()))
    expect(await store.get(id)).toMatchObject({ id, name: 'Reviews' })
    expect(await store.get('nope')).toBeUndefined()
  })

  it('keeps the list it has when a refresh fails, and says so', async () => {
    const { server, store } = setUp()
    server.addWorkflow(EMAIL, toInput('Reviews', draft()))
    server.setDown(true)
    await store.load()
    expect(store.state.value).toBe('failed')
    expect(store.error.value).toBeInstanceOf(ApiError)
    server.setDown(false)
    await store.load()
    server.setDown(true)
    await store.load()
    expect(store.state.value).toBe('ready')
    expect(store.list.value).toHaveLength(1)
  })

  it('shows a new state at once, and the old one again when it is not taken', async () => {
    const { server, store } = setUp()
    const id = server.addWorkflow(EMAIL, toInput('Reviews', draft()))
    await store.load()
    const taken = store.setEnabled(id, true)
    expect([store.find(id)?.enabled, store.isChanging(id)]).toEqual([true, true])
    expect(await taken).toMatchObject({ kind: 'saved', workflow: { enabled: true } })
    expect(store.isChanging(id)).toBe(false)

    server.setDown(true)
    const lost = store.setEnabled(id, false)
    expect(store.find(id)?.enabled).toBe(false)
    await expect(lost).rejects.toBeInstanceOf(ApiError)
    expect([store.find(id)?.enabled, store.isChanging(id)]).toEqual([true, false])
  })

  it('reads the list again when a change lands while it loads', async () => {
    const { server, store } = setUp()
    const id = server.addWorkflow(EMAIL, toInput('Reviews', draft()))
    await store.load()
    const release = server.hold('Workflows')
    const loading = store.load()
    await store.setEnabled(id, true)
    release()
    await loading
    expect(store.find(id)?.enabled).toBe(true)
  })

  it('forgets a workflow once the server has deleted it', async () => {
    const { server, store } = setUp()
    const id = server.addWorkflow(EMAIL, toInput('Reviews', draft()))
    await store.load()
    server.setDown(true)
    await expect(store.remove(id)).rejects.toBeInstanceOf(ApiError)
    expect(store.list.value).toHaveLength(1)
    server.setDown(false)
    await store.remove(id)
    expect(store.list.value).toEqual([])
    expect(server.workflowsOf(EMAIL)).toEqual([])
  })

  it('never shows an account the workflows of the one before', async () => {
    const { server, session, store } = setUp()
    server.add('bob', 'bob@example.com', 'another long password')
    server.addWorkflow(EMAIL, toInput('Reviews', draft()))
    await store.load()
    const release = server.hold('Workflows')
    const late = store.load()
    await session.signOut()
    expect(store.list.value).toEqual([])
    await session.signIn('bob', 'another long password')
    expect([store.state.value, store.list.value]).toEqual(['idle', []])
    release()
    await store.load()
    await late
    expect([store.state.value, store.list.value]).toEqual(['ready', []])
  })
})

describe('where a server error is', () => {
  const d = branched()

  it.each([
    ['name', { node: null, param: null, comparison: null }],
    ['workflow', { node: null, param: null, comparison: null }],
    ['trigger.repository', { node: 'trigger', param: 'repository', comparison: null }],
    ['reactions[0]', { node: 'node_2', param: null, comparison: null }],
    ['then[0].channel', { node: 'node_3', param: 'channel', comparison: null }],
    ['else[0]', { node: 'node_3', param: null, comparison: null }],
    ['condition.comparisons[1]', { node: 'condition', param: null, comparison: 1 }],
  ])('reads %s', (path, place) => {
    expect(placeOf(path, d)).toMatchObject(place)
  })

  it('reads nothing from a path it does not know', () => {
    expect(placeOf('somewhere', d)).toBeNull()
  })
})
