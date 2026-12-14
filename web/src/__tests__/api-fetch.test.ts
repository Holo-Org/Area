// @vitest-environment node
import { afterEach, beforeEach, describe, expect, it, vi } from 'vitest'
import { apiFetch } from '@/platform'

const capacitor = vi.hoisted(() => ({ native: false, request: vi.fn() }))

vi.mock('@capacitor/core', () => ({
  Capacitor: { isNativePlatform: () => capacitor.native },
  CapacitorHttp: { request: capacitor.request },
}))

const endpoint = 'http://10.0.2.2:8080/graphql'
const query = JSON.stringify({ query: '{ me { id } }' })

afterEach(() => {
  capacitor.request.mockReset()
  vi.unstubAllGlobals()
})

describe('apiFetch on the web', () => {
  beforeEach(() => {
    capacitor.native = false
  })

  it('is the browser fetch', async () => {
    const answer = new Response('{}')
    const fetch = vi.fn().mockResolvedValue(answer)
    vi.stubGlobal('fetch', fetch)
    const init = { method: 'POST', body: query }

    expect(await apiFetch('/graphql', init)).toBe(answer)
    expect(fetch).toHaveBeenCalledWith('/graphql', init)
    expect(capacitor.request).not.toHaveBeenCalled()
  })
})

describe('apiFetch in the app', () => {
  beforeEach(() => {
    capacitor.native = true
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('the WebView fetch was used')))
  })

  it('sends the method, headers and body through CapacitorHttp', async () => {
    capacitor.request.mockResolvedValue({ status: 200, headers: {}, data: '', url: endpoint })

    await apiFetch(endpoint, {
      method: 'POST',
      headers: { 'Content-Type': 'application/json', Authorization: 'Bearer abc' },
      body: query,
    })

    expect(capacitor.request).toHaveBeenCalledWith({
      url: endpoint,
      method: 'POST',
      headers: { 'content-type': 'application/json', authorization: 'Bearer abc' },
      data: query,
      responseType: 'text',
    })
  })

  it('sends no body with a GET', async () => {
    capacitor.request.mockResolvedValue({ status: 200, headers: {}, data: '', url: endpoint })

    await apiFetch(endpoint)

    expect(capacitor.request).toHaveBeenCalledWith(
      expect.objectContaining({ method: 'GET', data: undefined }),
    )
  })

  it('turns a JSON answer, which the plugin parses, back into a body', async () => {
    const data = { data: { me: { id: '7', name: 'Ada' } } }
    capacitor.request.mockResolvedValue({
      status: 200,
      headers: { 'Content-Type': 'application/json', 'X-Request-Id': 'f00d' },
      data,
      url: endpoint,
    })

    const response = await apiFetch(endpoint, { method: 'POST', body: query })

    expect(response).toBeInstanceOf(Response)
    expect(response.ok).toBe(true)
    expect(response.headers.get('x-request-id')).toBe('f00d')
    expect(await response.json()).toEqual(data)
  })

  it('keeps any other answer as text, with its status', async () => {
    capacitor.request.mockResolvedValue({
      status: 413,
      headers: { 'Content-Type': 'text/plain; charset=utf-8' },
      data: 'request body too large\n',
      url: endpoint,
    })

    const response = await apiFetch(endpoint, { method: 'POST', body: query })

    expect(response.status).toBe(413)
    expect(await response.text()).toBe('request body too large\n')
  })

  it('gives a bodiless status no body', async () => {
    capacitor.request.mockResolvedValue({ status: 204, headers: {}, data: '', url: endpoint })

    const response = await apiFetch(endpoint, { method: 'POST', body: query })

    expect(response.status).toBe(204)
    expect(response.body).toBeNull()
  })

  it('drops a header name a Response cannot hold', async () => {
    capacitor.request.mockResolvedValue({
      status: 200,
      headers: { 'HTTP/1.1 200 OK': '', 'Cache-Control': 'no-store' },
      data: '',
      url: endpoint,
    })

    const response = await apiFetch(endpoint)

    expect([...response.headers]).toEqual([['cache-control', 'no-store']])
  })

  it('rejects with a TypeError, as fetch does, when the server cannot be reached', async () => {
    const failure = new Error('Failed to connect to /10.0.2.2:8080')
    capacitor.request.mockRejectedValue(failure)

    const request = apiFetch(endpoint, { method: 'POST', body: query })

    await expect(request).rejects.toThrow(TypeError)
    await expect(request).rejects.toHaveProperty('cause', failure)
  })
})
