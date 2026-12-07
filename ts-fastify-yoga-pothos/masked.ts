import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import { schema } from './schema.ts'

// maskedErrors is already on; isDev: false stops NODE_ENV=development from adding the original error.
const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }>({ schema, maskedErrors: { isDev: false } })
const app = Fastify()
app.route({
  url: yoga.graphqlEndpoint,
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
app.listen({ port: 4100 })
