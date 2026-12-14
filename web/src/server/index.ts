import { inject, readonly, ref, type App, type InjectionKey } from 'vue'
import { parseServerAddress } from './address'

export * from './address'

export const SERVER_ADDRESS_STORAGE_KEY = 'area.server'

export interface ServerAddress {
  address: Readonly<{ value: string | null }>
  save(address: string): void
}

const SERVER_ADDRESS_KEY: InjectionKey<ServerAddress> = Symbol('server-address')

function savedAddress(storage: Storage): string | null {
  const parsed = parseServerAddress(storage.getItem(SERVER_ADDRESS_STORAGE_KEY) ?? '')
  return parsed.ok ? parsed.address : null
}

export function createServerAddress(storage: Storage = localStorage) {
  const address = ref<string | null>(savedAddress(storage))

  const server: ServerAddress = {
    address: readonly(address),
    save(value) {
      address.value = value
      storage.setItem(SERVER_ADDRESS_STORAGE_KEY, value)
    },
  }

  return {
    ...server,
    install(app: App) {
      app.provide(SERVER_ADDRESS_KEY, server)
    },
  }
}

export function useServerAddress(): ServerAddress {
  const server = inject(SERVER_ADDRESS_KEY)
  if (!server) throw new Error('useServerAddress needs the plugin from createServerAddress')
  return server
}
