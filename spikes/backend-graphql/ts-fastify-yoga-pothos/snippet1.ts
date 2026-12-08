import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type Node = { id: string; kind: 'TRIGGER' | 'REACTION' | 'CONDITION' }
type Workflow = { id: string; name: string; enabled: boolean; nodes: Node[] }
const workflows: Workflow[] = [
  { id: '1', name: 'Mail to Discord', enabled: true, nodes: [{ id: 'n1', kind: 'TRIGGER' }] },
]

const builder = new SchemaBuilder<{ Objects: { Workflow: Workflow; Node: Node } }>({})
const NodeKind = builder.enumType('NodeKind', { values: ['TRIGGER', 'REACTION', 'CONDITION'] as const })
builder.objectType('Node', {
  fields: (t) => ({ id: t.exposeID('id'), kind: t.field({ type: NodeKind, resolve: (n) => n.kind }) }),
})
builder.objectType('Workflow', {
  fields: (t) => ({
    id: t.exposeID('id'),
    name: t.exposeString('name'),
    enabled: t.exposeBoolean('enabled'),
    nodes: t.field({ type: ['Node'], resolve: (w) => w.nodes }),
  }),
})
builder.queryType({ fields: (t) => ({ workflows: t.field({ type: ['Workflow'], resolve: () => workflows }) }) })

const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }>({ schema: builder.toSchema() })
const app = Fastify()
app.route({
  url: yoga.graphqlEndpoint, // /graphql, GraphiQL on GET in a browser
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
app.listen({ port: 4000 })
