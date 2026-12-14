import { apiFetch } from '@/platform'
import type { TypedDocumentString } from './generated/graphql'

export type ApiErrorKind = 'no-server' | 'network' | 'unauthenticated' | 'graphql' | 'http'

export class ApiError extends Error {
  readonly kind: ApiErrorKind
  readonly status: number | null
  readonly code: string | null
  readonly cause: unknown

  constructor(
    kind: ApiErrorKind,
    message: string,
    details: { status?: number; code?: string | null; cause?: unknown } = {},
  ) {
    super(message)
    this.name = 'ApiError'
    this.cause = details.cause
    this.kind = kind
    this.status = details.status ?? null
    this.code = details.code ?? null
  }
}

export interface ApiClientOptions {
  endpoint(): string | null
  token?(): string | null
  onUnauthenticated?(): void
}

type VariablesArgument<TVariables> =
  TVariables extends Record<string, never> ? [] : [variables: TVariables]

export interface ApiClient {
  request<TResult, TVariables>(
    document: TypedDocumentString<TResult, TVariables>,
    ...variables: VariablesArgument<TVariables>
  ): Promise<TResult>
}

interface GraphQLResponse {
  data?: unknown
  errors?: { message?: string; extensions?: { code?: unknown } }[]
}

export function createApiClient(options: ApiClientOptions): ApiClient {
  function unauthenticated(message: string, details: { status?: number; code?: string }) {
    options.onUnauthenticated?.()
    return new ApiError('unauthenticated', message, details)
  }

  async function post(endpoint: string, body: string): Promise<Response> {
    const headers: Record<string, string> = { 'Content-Type': 'application/json' }
    const token = options.token?.()
    if (token) headers.Authorization = `Bearer ${token}`
    try {
      return await apiFetch(endpoint, { method: 'POST', headers, body })
    } catch (cause) {
      throw new ApiError('network', 'the server cannot be reached', { cause })
    }
  }

  return {
    async request<TResult, TVariables>(
      document: TypedDocumentString<TResult, TVariables>,
      ...[variables]: VariablesArgument<TVariables>
    ): Promise<TResult> {
      const endpoint = options.endpoint()
      if (endpoint === null) throw new ApiError('no-server', 'no server address is set')

      const response = await post(endpoint, JSON.stringify({ query: String(document), variables }))
      const status = response.status
      if (status === 401) throw unauthenticated('the session is not valid', { status })

      let result: GraphQLResponse
      try {
        result = await response.json()
      } catch (cause) {
        throw new ApiError('http', `the server answered ${status} without GraphQL`, {
          status,
          cause,
        })
      }

      const [error] = result.errors ?? []
      if (error) {
        const code = typeof error.extensions?.code === 'string' ? error.extensions.code : null
        const message = error.message ?? 'the server refused the operation'
        if (code === 'UNAUTHENTICATED') throw unauthenticated(message, { status, code })
        throw new ApiError('graphql', message, { status, code })
      }
      if (!response.ok || result.data == null) {
        throw new ApiError('http', `the server answered ${status} without data`, { status })
      }
      return result.data as TResult
    },
  }
}
