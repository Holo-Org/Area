import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type User = { id: string }
type Context = { user: User | null }

const builder = new SchemaBuilder<{ Context: Context }>({})
builder.queryType({
  fields: (t) => ({ me: t.string({ nullable: true, resolve: (_, __, ctx) => ctx.user?.id ?? null }) }),
})

// Stub: a real app verifies the token (JWT / session lookup).
const userFromAuthHeader = (h: string | null): User | null =>
  h?.startsWith('Bearer ') ? { id: h.slice('Bearer '.length) } : null

interface NextContext { params: Promise<Record<string, string>> }
const { handleRequest } = createYoga<NextContext, Context>({
  schema: builder.toSchema(),
  graphqlEndpoint: '/graphql',
  fetchAPI: { Response },
  // Route Handlers have no per-request middleware chain: the context factory plays that role.
  context: ({ request }) => ({ user: userFromAuthHeader(request.headers.get('authorization')) }),
})
export { handleRequest as GET, handleRequest as POST, handleRequest as OPTIONS }
