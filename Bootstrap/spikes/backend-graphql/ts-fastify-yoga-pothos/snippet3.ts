import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type User = { id: string }
type Context = { user: User | null }

const builder = new SchemaBuilder<{ Context: Context }>({})
builder.queryType({
  fields: (t) => ({ me: t.string({ nullable: true, resolve: (_, __, ctx) => ctx.user?.id ?? null }) }),
})

// Stub: a real app verifies the token (JWT / session lookup).
const userFromAuthHeader = (h?: string): User | null =>
  h?.startsWith('Bearer ') ? { id: h.slice('Bearer '.length) } : null

const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }, Context>({
  schema: builder.toSchema(),
  context: ({ req }) => ({ user: req.user }), // set by the Fastify hook below
})

declare module 'fastify' { interface FastifyRequest { user: User | null } }
const app = Fastify()
app.decorateRequest('user', null)
app.addHook('onRequest', async (req) => { req.user = userFromAuthHeader(req.headers.authorization) })

app.route({
  url: yoga.graphqlEndpoint,
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
// Plain HTTP route next to /graphql
app.get<{ Params: { service: string } }>('/oauth/:service/callback', async (req) =>
  `OAuth callback for ${req.params.service} (code=${(req.query as any).code ?? ''})`)
app.listen({ port: 4000 })
