import { inject, type App, type InjectionKey } from 'vue'
import { isNativeApp } from '@/platform'
import { createApiClient, type ApiClient } from './client'

export { graphql } from './generated'
export type { ResultOf, VariablesOf } from '@graphql-typed-document-node/core'
export { ApiError, createApiClient } from './client'
export type { ApiClient, ApiClientOptions, ApiErrorKind } from './client'
export { meQuery } from './me'

export interface AppApiOptions {
  address: Readonly<{ value: string | null }>
  token?(): string | null
  onUnauthenticated?(): void
}

const API_KEY: InjectionKey<ApiClient> = Symbol('api')

function graphqlEndpoint(address: string | null): string | null {
  if (!isNativeApp()) return '/graphql'
  return address === null ? null : `${address}/graphql`
}

export function createAppApi(options: AppApiOptions) {
  const client = createApiClient({
    endpoint: () => graphqlEndpoint(options.address.value),
    token: options.token,
    onUnauthenticated: options.onUnauthenticated,
  })

  return {
    ...client,
    install(app: App) {
      app.provide(API_KEY, client)
    },
  }
}

export function useApi(): ApiClient {
  const api = inject(API_KEY)
  if (!api) throw new Error('useApi needs the plugin from createAppApi')
  return api
}
