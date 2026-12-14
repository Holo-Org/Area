import { computed, inject, readonly, ref, type App, type ComputedRef, type InjectionKey } from 'vue'

export const SESSION_STORAGE_KEY = 'area.session'

export interface Session {
  email: Readonly<{ value: string | null }>
  isSignedIn: ComputedRef<boolean>
  signIn(email: string): void
  signOut(): void
}

const SESSION_KEY: InjectionKey<Session> = Symbol('session')

export function createAppSession(storage: Storage = sessionStorage) {
  const email = ref<string | null>(storage.getItem(SESSION_STORAGE_KEY))

  const session: Session = {
    email: readonly(email),
    isSignedIn: computed(() => email.value !== null),
    signIn(value) {
      email.value = value
      storage.setItem(SESSION_STORAGE_KEY, value)
    },
    signOut() {
      email.value = null
      storage.removeItem(SESSION_STORAGE_KEY)
    },
  }

  return {
    ...session,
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
