// What the API could hand the client: a workflow whose author controls both strings.
export const hostile = {
  name: '<img src=x onerror="window.__pwned=1">',
  link: 'javascript:window.__pwned=2',
}

// What the ticket #39 token looks like to the page: an opaque value in sessionStorage.
export const TOKEN_KEY = 'area.token'
export const FAKE_TOKEN = 'FAKE-opaque-token-0123456789abcdef'
