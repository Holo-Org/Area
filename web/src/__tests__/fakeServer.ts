import type { App } from 'vue'
import { ApiError, type ApiClient } from '@/api'
import type { NodeInput, WorkflowFieldsFragment, WorkflowInput } from '@/api/generated/graphql'
import type { WorkflowError } from '@/workflows'
import { CHANNELS, serverCatalogue } from './catalogue'
import type { Auth } from '@/session'

interface FakeAccount {
  username: string
  email: string
  password: string
  emailConfirmed: boolean
}

export interface Call {
  operation: string
  variables: Record<string, unknown>
  token: string | null
}

export const CODE = '123456'

const COMPONENTS = new Set([
  'github.review_requested',
  'discord.post_message',
  'todoist.create_task',
])

type Branch = 'THEN' | 'ELSE' | null

function list<T>(value: T | T[] | null | undefined): T[] {
  return Array.isArray(value) ? value : value ? [value] : []
}

function node(input: NodeInput, branch: Branch) {
  return {
    __typename: 'WorkflowNode' as const,
    component: input.component,
    branch,
    settings: list(input.settings).map(({ parameter, value, label }) => ({
      __typename: 'Setting' as const,
      parameter,
      value,
      label: label ?? null,
    })),
  }
}

function stored(id: string, input: WorkflowInput, enabled: boolean): WorkflowFieldsFragment {
  const c = input.condition
  return {
    __typename: 'Workflow',
    id,
    name: input.name.trim(),
    enabled,
    trigger: node(input.trigger, null),
    reactions: [
      ...list(input.reactions).map((n) => node(n, null)),
      ...list(c?.then).map((n) => node(n, 'THEN')),
      ...list(c?.else).map((n) => node(n, 'ELSE')),
    ],
    condition: c
      ? {
          __typename: 'Condition',
          connective: c.connective,
          comparisons: list(c.comparisons).map(({ keyPath, comparison, value }) => ({
            __typename: 'ConditionComparison' as const,
            keyPath,
            comparison,
            value: value ?? null,
          })),
        }
      : null,
  }
}

function validate(input: WorkflowInput): WorkflowError[] {
  const errors: WorkflowError[] = []
  if (!input.name.trim()) {
    errors.push({ code: 'NAME_REQUIRED', path: 'name', message: 'a workflow needs a name' })
  }
  const check = (n: NodeInput, path: string) => {
    if (!COMPONENTS.has(n.component)) {
      errors.push({ code: 'UNKNOWN_COMPONENT', path, message: `no component ${n.component}` })
    }
  }
  check(input.trigger, 'trigger')
  list(input.reactions).forEach((n, i) => check(n, `reactions[${i}]`))
  list(input.condition?.then).forEach((n, i) => check(n, `then[${i}]`))
  list(input.condition?.else).forEach((n, i) => check(n, `else[${i}]`))
  return errors
}

export function fakeServer() {
  const accounts: FakeAccount[] = []
  const tokens = new Map<string, FakeAccount>()
  const calls: Call[] = []
  const workflows = new Map<string, { owner: FakeAccount; workflow: WorkflowFieldsFragment }>()
  let refusal: WorkflowError[] | null = null
  let nextWorkflow = 1
  let attemptsLeft = 4
  let down = false

  function add(username: string, email: string, password: string, emailConfirmed = true) {
    const account = { username, email, password, emailConfirmed }
    accounts.push(account)
    return account
  }

  function open(account: FakeAccount) {
    const token = `token-${account.username}-${tokens.size}`
    tokens.set(token, account)
    return token
  }

  const view = ({ username, email, emailConfirmed }: FakeAccount) => ({
    username,
    email,
    emailConfirmed,
  })

  function signedIn(token: string | null) {
    const account = token ? tokens.get(token) : undefined
    if (!account) throw new ApiError('unauthenticated', 'no session')
    return account
  }

  function owned(account: FakeAccount) {
    return [...workflows.values()].filter((w) => w.owner === account).map((w) => w.workflow)
  }

  function save(input: WorkflowInput, id: string, account: FakeAccount, enabled: boolean) {
    const errors = refusal ?? validate(input)
    refusal = null
    if (errors.length) return { __typename: 'InvalidWorkflow', errors }
    const workflow = stored(id, input, enabled)
    workflows.set(id, { owner: account, workflow })
    return { __typename: 'WorkflowSaved', workflow }
  }

  function addWorkflow(email: string, input: WorkflowInput, enabled = false) {
    const account = accounts.find((a) => a.email === email)
    if (!account) throw new Error(`no account ${email}`)
    const id = `wf-${nextWorkflow++}`
    workflows.set(id, { owner: account, workflow: stored(id, input, enabled) })
    return id
  }

  const transport = async (
    query: string,
    variables: Record<string, unknown>,
    token: string | null,
  ): Promise<unknown> => {
    const operation = /^(?:query|mutation)\s+(\w+)/.exec(query.trim())?.[1] ?? ''
    calls.push({ operation, variables, token })
    if (down) throw new ApiError('network', 'down')
    switch (operation) {
      case 'Register': {
        const input = variables.input as { username: string; email: string; password: string }
        if (input.password.toLowerCase().includes('password')) {
          return {
            register: { __typename: 'InvalidInput', field: 'PASSWORD', reason: 'COMMON_PASSWORD' },
          }
        }
        if (accounts.some((a) => a.username === input.username)) {
          return { register: { __typename: 'UsernameTaken', message: 'taken' } }
        }
        if (!accounts.some((a) => a.email === input.email && a.emailConfirmed)) {
          add(input.username, input.email, input.password, false)
        }
        return { register: { __typename: 'Registered', email: input.email } }
      }
      case 'SignIn': {
        const { login, password } = variables.input as { login: string; password: string }
        const account = accounts.find(
          (a) =>
            (a.username === login || (a.emailConfirmed && a.email === login)) &&
            a.password === password,
        )
        if (!account) return { signIn: { __typename: 'InvalidCredentials', message: 'no' } }
        return { signIn: { __typename: 'SignedIn', token: open(account), account: view(account) } }
      }
      case 'ConfirmEmail': {
        const account = signedIn(token)
        if (attemptsLeft === 0) return { confirmEmail: { __typename: 'CodeExpired', message: 'x' } }
        if (variables.code !== CODE) {
          attemptsLeft--
          return { confirmEmail: { __typename: 'WrongCode', attemptsLeft } }
        }
        account.emailConfirmed = true
        return { confirmEmail: { __typename: 'EmailConfirmed', account: view(account) } }
      }
      case 'ResendConfirmation': {
        const account = signedIn(token)
        attemptsLeft = 4
        return account.emailConfirmed
          ? { resendConfirmation: { __typename: 'AlreadyConfirmed', account: view(account) } }
          : { resendConfirmation: { __typename: 'ConfirmationSent', email: account.email } }
      }
      case 'Me': {
        const account = token ? tokens.get(token) : undefined
        return { me: account ? view(account) : null }
      }
      case 'SignOut':
        if (token) tokens.delete(token)
        return { signOut: true }
      case 'Catalogue':
        return { catalogue: serverCatalogue(variables.locale === 'FR' ? 'fr' : 'en') }
      case 'ParameterOptions': {
        signedIn(token)
        if (variables.component !== 'discord.post_message' || variables.parameter !== 'channel') {
          throw new ApiError('graphql', 'no such parameter', { code: 'NOT_FOUND' })
        }
        const search = String(variables.search).toLowerCase()
        return {
          parameterOptions: CHANNELS.filter((c) => c.label.includes(search)).map((c) => ({
            __typename: 'Option',
            ...c,
          })),
        }
      }
      case 'Workflows': {
        const mine = owned(signedIn(token))
        const after = variables.after as string | null | undefined
        const from = after ? mine.findIndex((w) => w.id === after) + 1 : 0
        return { workflows: mine.slice(from, from + (variables.first as number)) }
      }
      case 'Workflow': {
        const account = signedIn(token)
        const found = workflows.get(variables.id as string)
        return { workflow: found?.owner === account ? found.workflow : null }
      }
      case 'CreateWorkflow': {
        const account = signedIn(token)
        const input = variables.input as WorkflowInput
        return { createWorkflow: save(input, `wf-${nextWorkflow++}`, account, false) }
      }
      case 'UpdateWorkflow': {
        const account = signedIn(token)
        const id = variables.id as string
        const found = workflows.get(id)
        if (found?.owner !== account) {
          return { updateWorkflow: { __typename: 'WorkflowNotFound', message: 'not found' } }
        }
        const input = variables.input as WorkflowInput
        return { updateWorkflow: save(input, id, account, found.workflow.enabled) }
      }
    }
    throw new ApiError('graphql', `unknown operation ${operation}`)
  }

  function connect(auth: Auth): ApiClient & { install(app: App): void } {
    return {
      async request(document: unknown, ...[variables]: unknown[]) {
        try {
          return (await transport(
            String(document),
            (variables ?? {}) as Record<string, unknown>,
            auth.token(),
          )) as never
        } catch (error) {
          if (error instanceof ApiError && error.kind === 'unauthenticated') {
            auth.onUnauthenticated()
          }
          throw error
        }
      },
      install() {},
    }
  }

  return {
    connect,
    transport,
    calls,
    add,
    open,
    account: (email: string) => accounts.find((a) => a.email === email),
    addWorkflow,
    workflowsOf: (email: string) =>
      [...workflows.values()].filter((w) => w.owner.email === email).map((w) => w.workflow),
    dropWorkflow: (id: string) => workflows.delete(id),
    refuseNext: (errors: WorkflowError[]) => {
      refusal = errors
    },
    revokeAll: () => tokens.clear(),
    setDown: (value: boolean) => {
      down = value
    },
  }
}

export type FakeServer = ReturnType<typeof fakeServer>
