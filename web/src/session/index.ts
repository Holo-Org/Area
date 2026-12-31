import { computed, inject, readonly, ref, type App, type ComputedRef, type InjectionKey } from 'vue'
import { meQuery, type ApiClient } from '@/api'
import { isNativeApp, type KeyValueStorage } from '@/platform'
import {
  confirmEmailMutation,
  registerMutation,
  resendConfirmationMutation,
  signInMutation,
  signOutMutation,
} from './operations'

export const SESSION_STORAGE_KEY = 'area.session'
export const ACCOUNT_STORAGE_KEY = 'area.account'
export const STARTED_STORAGE_KEY = 'area.session-started'

export interface Account {
  username: string
  email: string
  emailConfirmed: boolean
}

export type InputField = 'username' | 'email' | 'password'
export type InputReason =
  'TOO_SHORT' | 'TOO_LONG' | 'INVALID_FORMAT' | 'COMMON_PASSWORD' | 'CONTAINS_USERNAME'

type Wait = { kind: 'tooManyRequests' | 'serverBusy'; retryAfter: number }

export type SignInOutcome =
  { kind: 'signedIn'; account: Account } | { kind: 'invalidCredentials' } | Wait

export type RegisterOutcome =
  | { kind: 'registered'; email: string }
  | { kind: 'usernameTaken' }
  | { kind: 'invalidInput'; field: InputField; reason: InputReason }
  | Wait

export type ConfirmOutcome =
  { kind: 'confirmed' } | { kind: 'wrongCode'; attemptsLeft: number } | { kind: 'codeExpired' }

export type ResendOutcome =
  | { kind: 'sent'; email: string }
  | { kind: 'alreadyConfirmed' }
  | { kind: 'tooManyRequests'; retryAfter: number }

export interface Session {
  account: Readonly<{ value: Account | null }>
  isSignedIn: ComputedRef<boolean>
  /** Null while signed out, and in the Android app, whose sessions last for weeks. */
  startedAt: ComputedRef<number | null>
  register(username: string, email: string, password: string): Promise<RegisterOutcome>
  signIn(login: string, password: string): Promise<SignInOutcome>
  confirmEmail(code: string): Promise<ConfirmOutcome>
  resendConfirmation(): Promise<ResendOutcome>
  refresh(): Promise<void>
  signOut(): Promise<void>
  onEnded(listener: () => void): void
}

export interface Auth {
  token(): string | null
  onUnauthenticated(): void
}

const SESSION_KEY: InjectionKey<Session> = Symbol('session')

function savedAccount(storage: KeyValueStorage): Account | null {
  try {
    const saved = JSON.parse(storage.getItem(ACCOUNT_STORAGE_KEY) ?? 'null')
    return saved && typeof saved.email === 'string' ? saved : null
  } catch {
    return null
  }
}

function wait(result: { __typename: string; retryAfterSeconds: number }): Wait {
  return {
    kind: result.__typename === 'ServerBusy' ? 'serverBusy' : 'tooManyRequests',
    retryAfter: Number(result.retryAfterSeconds),
  }
}

function accountOf(value: Account): Account {
  return { username: value.username, email: value.email, emailConfirmed: value.emailConfirmed }
}

export function createAppSession<Client extends ApiClient>(
  connect: (auth: Auth) => Client,
  storage: KeyValueStorage = sessionStorage,
) {
  const token = ref<string | null>(storage.getItem(SESSION_STORAGE_KEY))
  const account = ref<Account | null>(token.value ? savedAccount(storage) : null)
  const startedAt = ref(Number(storage.getItem(STARTED_STORAGE_KEY)) || Date.now())
  const listeners: (() => void)[] = []

  function setAccount(value: Account | null) {
    account.value = value
    if (value) storage.setItem(ACCOUNT_STORAGE_KEY, JSON.stringify(value))
    else storage.removeItem(ACCOUNT_STORAGE_KEY)
  }

  function clear() {
    token.value = null
    storage.removeItem(SESSION_STORAGE_KEY)
    storage.removeItem(STARTED_STORAGE_KEY)
    setAccount(null)
  }

  function end() {
    if (token.value === null) return
    clear()
    listeners.forEach((listener) => listener())
  }

  let signingOut = false
  const api = connect({
    token: () => token.value,
    onUnauthenticated: () => (signingOut ? undefined : end()),
  })

  const session: Session = {
    account: readonly(account),
    isSignedIn: computed(() => token.value !== null),
    startedAt: computed(() => (token.value === null || isNativeApp() ? null : startedAt.value)),
    async register(username, email, password) {
      const { register: result } = await api.request(registerMutation, {
        input: { username, email, password },
      })
      switch (result.__typename) {
        case 'Registered':
          return { kind: 'registered', email: result.email }
        case 'UsernameTaken':
          return { kind: 'usernameTaken' }
        case 'InvalidInput':
          return {
            kind: 'invalidInput',
            field: result.field.toLowerCase() as InputField,
            reason: result.reason,
          }
        default:
          return wait(result)
      }
    },
    async signIn(login, password) {
      const { signIn: result } = await api.request(signInMutation, { input: { login, password } })
      switch (result.__typename) {
        case 'SignedIn':
          token.value = result.token
          startedAt.value = Date.now()
          storage.setItem(SESSION_STORAGE_KEY, result.token)
          storage.setItem(STARTED_STORAGE_KEY, String(startedAt.value))
          setAccount(accountOf(result.account))
          return { kind: 'signedIn', account: accountOf(result.account) }
        case 'InvalidCredentials':
          return { kind: 'invalidCredentials' }
        default:
          return wait(result)
      }
    },
    async confirmEmail(code) {
      const { confirmEmail: result } = await api.request(confirmEmailMutation, { code })
      switch (result.__typename) {
        case 'EmailConfirmed':
          setAccount(accountOf(result.account))
          return { kind: 'confirmed' }
        case 'WrongCode':
          return { kind: 'wrongCode', attemptsLeft: result.attemptsLeft }
        default:
          return { kind: 'codeExpired' }
      }
    },
    async resendConfirmation() {
      const { resendConfirmation: result } = await api.request(resendConfirmationMutation)
      switch (result.__typename) {
        case 'ConfirmationSent':
          return { kind: 'sent', email: result.email }
        case 'AlreadyConfirmed':
          setAccount(accountOf(result.account))
          return { kind: 'alreadyConfirmed' }
        default:
          return { kind: 'tooManyRequests', retryAfter: result.retryAfterSeconds }
      }
    },
    async refresh() {
      if (token.value === null) return
      const { me } = await api.request(meQuery)
      if (me) setAccount(accountOf(me))
      else end()
    },
    async signOut() {
      if (token.value !== null) {
        signingOut = true
        await api.request(signOutMutation).catch(() => undefined)
        signingOut = false
      }
      clear()
    },
    onEnded(listener) {
      listeners.push(listener)
    },
  }

  return {
    ...session,
    api,
    install(app: App) {
      app.provide(SESSION_KEY, session)
    },
  }
}

export function useSession(): Session {
  const session = inject(SESSION_KEY)
  if (!session) throw new Error('useSession needs the plugin from createAppSession')
  return session
}
