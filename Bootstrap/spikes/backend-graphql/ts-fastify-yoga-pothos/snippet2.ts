import Fastify, { FastifyReply, FastifyRequest } from 'fastify'
import { createYoga } from 'graphql-yoga'
import SchemaBuilder from '@pothos/core'

type NodeKind = 'TRIGGER' | 'REACTION' | 'CONDITION'
type Node = { id: string; kind: NodeKind }
type Workflow = { id: string; name: string; enabled: boolean; nodes: Node[] }
class ValidationError { constructor(public field: string, public message: string) {} }
const workflows: Workflow[] = []

const builder = new SchemaBuilder<{ Objects: { Workflow: Workflow; Node: Node } }>({})
const NodeKindEnum = builder.enumType('NodeKind', { values: ['TRIGGER', 'REACTION', 'CONDITION'] as const })
const NodeRef = builder.objectType('Node', {
  fields: (t) => ({ id: t.exposeID('id'), kind: t.field({ type: NodeKindEnum, resolve: (n) => n.kind }) }),
})
const WorkflowRef = builder.objectType('Workflow', {
  isTypeOf: (v) => !(v instanceof ValidationError),
  fields: (t) => ({
    id: t.exposeID('id'),
    name: t.exposeString('name'),
    enabled: t.exposeBoolean('enabled'),
    nodes: t.field({ type: [NodeRef], resolve: (w) => w.nodes }),
  }),
})
const ValidationErrorRef = builder.objectType(ValidationError, {
  name: 'ValidationError',
  isTypeOf: (v) => v instanceof ValidationError,
  fields: (t) => ({ field: t.exposeString('field'), message: t.exposeString('message') }),
})
const CreateWorkflowResult = builder.unionType('CreateWorkflowResult', { types: [WorkflowRef, ValidationErrorRef] })
const NodeInput = builder.inputType('NodeInput', { fields: (t) => ({ kind: t.field({ type: NodeKindEnum, required: true }) }) })
const CreateWorkflowInput = builder.inputType('CreateWorkflowInput', {
  fields: (t) => ({ name: t.string({ required: true }), nodes: t.field({ type: [NodeInput], required: true }) }),
})

// Domain rule (stub): a workflow needs a trigger node.
function validate(nodes: { kind: NodeKind }[]): ValidationError | null {
  return nodes.some((n) => n.kind === 'TRIGGER') ? null : new ValidationError('nodes', 'A workflow needs a trigger node')
}

builder.queryType({ fields: (t) => ({ workflows: t.field({ type: [WorkflowRef], resolve: () => workflows }) }) })
builder.mutationType({
  fields: (t) => ({
    createWorkflow: t.field({
      type: CreateWorkflowResult,
      args: { input: t.arg({ type: CreateWorkflowInput, required: true }) },
      resolve: (_, { input }) => {
        const error = validate(input.nodes)
        if (error) return error
        const wf: Workflow = {
          id: String(workflows.length + 1), name: input.name, enabled: false,
          nodes: input.nodes.map((n, i) => ({ id: `n${i + 1}`, kind: n.kind })),
        }
        workflows.push(wf)
        return wf
      },
    }),
  }),
})

const yoga = createYoga<{ req: FastifyRequest; reply: FastifyReply }>({ schema: builder.toSchema() })
const app = Fastify()
app.route({
  url: yoga.graphqlEndpoint,
  method: ['GET', 'POST', 'OPTIONS'],
  handler: (req, reply) => yoga.handleNodeRequestAndResponse(req, reply, { req, reply }),
})
app.listen({ port: 4000 })
