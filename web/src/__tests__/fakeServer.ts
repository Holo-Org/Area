import type { App } from 'vue'
import { ApiError, type ApiClient } from '@/api'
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

export function fakeServer() {
  const accounts: FakeAccount[] = []
  const tokens = new Map<string, FakeAccount>()
  const calls: Call[] = []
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
    revokeAll: () => tokens.clear(),
    setDown: (value: boolean) => {
      down = value
    },
  }
}

export type FakeServer = ReturnType<typeof fakeServer>
