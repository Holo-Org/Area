import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import { schema } from './schema.ts'

const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }>({ schema })
const app = Fastify()
app.route({
  url: yoga.graphqlEndpoint,
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
app.listen({ port: 4100 })
