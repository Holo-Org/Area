import { CapacitorHttp, type HttpResponse } from '@capacitor/core'
import { isNativeApp } from './native'

const HEADER_NAME = /^[!#$%&'*+.^_`|~0-9A-Za-z-]+$/
const NULL_BODY_STATUSES = new Set([101, 103, 204, 205, 304])

export function apiFetch(input: RequestInfo | URL, init?: RequestInit): Promise<Response> {
  return isNativeApp() ? nativeFetch(new Request(input, init)) : fetch(input, init)
}

async function nativeFetch(request: Request): Promise<Response> {
  const headers: Record<string, string> = {}
  request.headers.forEach((value, name) => {
    headers[name] = value
  })
  const hasBody = request.method !== 'GET' && request.method !== 'HEAD'

  let reply: HttpResponse
  try {
    reply = await CapacitorHttp.request({
      url: request.url,
      method: request.method,
      headers,
      data: hasBody ? await request.text() : undefined,
      responseType: 'text',
    })
  } catch (cause) {
    throw Object.assign(new TypeError('Failed to fetch'), { cause })
  }
  return toResponse(reply)
}

function toResponse(reply: HttpResponse): Response {
  const headers = new Headers()
  for (const [name, value] of Object.entries(reply.headers ?? {})) {
    if (HEADER_NAME.test(name)) headers.append(name, value)
  }
  if (NULL_BODY_STATUSES.has(reply.status)) {
    return new Response(null, { status: reply.status, headers })
  }
  // CapacitorHttp hands back a JSON body already parsed, whatever responseType asks for.
  const json = headers.get('Content-Type')?.includes('application/json') ?? false
  const body = json ? JSON.stringify(reply.data) : String(reply.data ?? '')
  return new Response(new Blob([body]), { status: reply.status, headers })
}
