// @vitest-environment node
import { createServer, type IncomingHttpHeaders } from 'node:http'
import type { AddressInfo } from 'node:net'
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { createApp, ref } from 'vue'
import { ApiError, createApiClient, createAppApi, meQuery, useApi } from '@/api'
import { TypedDocumentString } from '@/api/generated/graphql'

const capacitor = vi.hoisted(() => ({ native: false, request: vi.fn() }))

vi.mock('@capacitor/core', () => ({
  Capacitor: { isNativePlatform: () => capacitor.native },
  CapacitorHttp: { request: capacitor.request },
}))

const ada = {
  __typename: 'Account',
  id: '7',
  username: 'ada',
  email: 'ada@example.org',
  emailConfirmed: true,
}

function answer(body: unknown, status = 200) {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

let fetch: ReturnType<typeof vi.fn>

beforeEach(() => {
  capacitor.native = false
  fetch = vi.fn()
  vi.stubGlobal('fetch', fetch)
})

afterEach(() => {
  capacitor.request.mockReset()
  vi.unstubAllGlobals()
})

describe('createApiClient', () => {
  it('posts the operation with the session token and returns its data', async () => {
    fetch.mockResolvedValue(answer({ data: { __typename: 'Query', me: ada } }))
    const api = createApiClient({ endpoint: () => '/graphql', token: () => 'abc' })

    const result = await api.request(meQuery)

    expect(result.me?.username).toBe('ada')
    const [url, init] = fetch.mock.calls[0]!
    expect(url).toBe('/graphql')
    expect(init.method).toBe('POST')
    expect(init.headers).toEqual({
      'Content-Type': 'application/json',
      Authorization: 'Bearer abc',
    })
    expect(JSON.parse(init.body)).toEqual({ query: String(meQuery) })
  })

  it('sends the variables, and no Authorization header without a session', async () => {
    const signIn = new TypedDocumentString<
      { signIn: { __typename: 'SignedIn'; token: string } | { __typename: 'InvalidCredentials' } },
      { input: { login: string; password: string } }
    >('mutation SignIn($input: SignInInput!) { signIn(input: $input) { __typename } }')
    fetch.mockResolvedValue(
      answer({ data: { __typename: 'Mutation', signIn: { __typename: 'InvalidCredentials' } } }),
    )
    const api = createApiClient({ endpoint: () => '/graphql', token: () => null })

    const result = await api.request(signIn, { input: { login: 'ada', password: 'x' } })

    expect(result.signIn.__typename).toBe('InvalidCredentials')
    const [, init] = fetch.mock.calls[0]!
    expect(init.headers).not.toHaveProperty('Authorization')
    expect(JSON.parse(init.body).variables).toEqual({ input: { login: 'ada', password: 'x' } })
  })

  it('needs a server address', async () => {
    const api = createApiClient({ endpoint: () => null })

    await expect(api.request(meQuery)).rejects.toMatchObject({ kind: 'no-server' })
    expect(fetch).not.toHaveBeenCalled()
  })

  it('reports a server it cannot reach', async () => {
    fetch.mockRejectedValue(new TypeError('Failed to fetch'))
    const api = createApiClient({ endpoint: () => '/graphql' })

    const error = await api.request(meQuery).catch((e: unknown) => e)

    expect(error).toBeInstanceOf(ApiError)
    expect(error).toMatchObject({ kind: 'network', status: null })
  })

  it('reports a session the server refuses, by status or by code', async () => {
    const onUnauthenticated = vi.fn()
    const api = createApiClient({
      endpoint: () => '/graphql',
      token: () => 'old',
      onUnauthenticated,
    })

    fetch.mockResolvedValueOnce(new Response('', { status: 401 }))
    await expect(api.request(meQuery)).rejects.toMatchObject({
      kind: 'unauthenticated',
      status: 401,
    })

    fetch.mockResolvedValueOnce(
      answer({
        data: null,
        errors: [{ message: 'sign in first', extensions: { code: 'UNAUTHENTICATED' } }],
      }),
    )
    await expect(api.request(meQuery)).rejects.toMatchObject({
      kind: 'unauthenticated',
      code: 'UNAUTHENTICATED',
      message: 'sign in first',
    })

    expect(onUnauthenticated).toHaveBeenCalledTimes(2)
  })

  it('reports a GraphQL error with its code, even beside partial data', async () => {
    fetch.mockResolvedValue(
      answer({
        data: { __typename: 'Query', me: null },
        errors: [
          { message: 'confirm your address first', extensions: { code: 'EMAIL_UNCONFIRMED' } },
        ],
      }),
    )
    const api = createApiClient({ endpoint: () => '/graphql' })

    await expect(api.request(meQuery)).rejects.toMatchObject({
      kind: 'graphql',
      code: 'EMAIL_UNCONFIRMED',
    })
  })

  it('reports an answer that is not GraphQL', async () => {
    const api = createApiClient({ endpoint: () => '/graphql' })

    fetch.mockResolvedValueOnce(new Response('request body too large\n', { status: 413 }))
    await expect(api.request(meQuery)).rejects.toMatchObject({ kind: 'http', status: 413 })

    fetch.mockResolvedValueOnce(answer({}, 502))
    await expect(api.request(meQuery)).rejects.toMatchObject({ kind: 'http', status: 502 })
  })

  it('reaches a plain-HTTP server with a Bearer token', async () => {
    let received: { headers: IncomingHttpHeaders; body: string } | undefined
    const server = createServer((request, response) => {
      let body = ''
      request.on('data', (chunk) => (body += chunk))
      request.on('end', () => {
        received = { headers: request.headers, body }
        response.setHeader('Content-Type', 'application/json')
        response.end(JSON.stringify({ data: { __typename: 'Query', me: ada } }))
      })
    })
    await new Promise<void>((resolve) => server.listen(0, '127.0.0.1', resolve))
    vi.unstubAllGlobals()

    try {
      const { port } = server.address() as AddressInfo
      const api = createApiClient({
        endpoint: () => `http://127.0.0.1:${port}/graphql`,
        token: () => 'abc',
      })

      expect((await api.request(meQuery)).me).toEqual(ada)
      expect(received?.headers.authorization).toBe('Bearer abc')
      expect(received?.headers['content-type']).toBe('application/json')
      expect(JSON.parse(received!.body).query).toContain('query Me')
    } finally {
      server.close()
    }
  })
})

describe('createAppApi', () => {
  function provided(address: string | null) {
    const plugin = createAppApi({ address: ref(address), token: () => 'abc' })
    return createApp({}).use(plugin).runWithContext(useApi)
  }

  it('asks the server the page came from, on the web', async () => {
    fetch.mockResolvedValue(answer({ data: { __typename: 'Query', me: null } }))

    await provided('http://192.168.1.20:8080').request(meQuery)

    expect(fetch.mock.calls[0]![0]).toBe('/graphql')
  })

  it('asks the saved server through CapacitorHttp, in the app', async () => {
    capacitor.native = true
    capacitor.request.mockResolvedValue({
      status: 200,
      headers: { 'Content-Type': 'application/json' },
      data: { data: { __typename: 'Query', me: ada } },
      url: '',
    })

    const result = await provided('http://10.0.2.2:8080/area').request(meQuery)

    expect(result.me).toEqual(ada)
    expect(fetch).not.toHaveBeenCalled()
    expect(capacitor.request).toHaveBeenCalledWith(
      expect.objectContaining({
        url: 'http://10.0.2.2:8080/area/graphql',
        method: 'POST',
        headers: expect.objectContaining({ authorization: 'Bearer abc' }),
      }),
    )
  })

  it('needs a saved server, in the app', async () => {
    capacitor.native = true

    await expect(provided(null).request(meQuery)).rejects.toMatchObject({ kind: 'no-server' })
    expect(capacitor.request).not.toHaveBeenCalled()
  })

  it('is only there once installed', () => {
    expect(() => createApp({}).runWithContext(useApi)).toThrow(/createAppApi/)
  })
})
