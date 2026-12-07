import { GraphQLError } from 'graphql'
import SchemaBuilder from '@pothos/core'

type Workflow = { id: string; name: string }
const byId = new Map<string, Workflow>() // empty: no database in this prototype

// The expected, typed error the client must see. GraphQLError is what Yoga
// documents for errors meant for the client.
export class NotFoundError extends GraphQLError {
  constructor() { super('workflow not found', { extensions: { code: 'NOT_FOUND' } }) }
}

const builder = new SchemaBuilder<{ Objects: { Workflow: Workflow } }>({})
const WorkflowRef = builder.objectType('Workflow', {
  fields: (t) => ({ id: t.exposeID('id'), name: t.exposeString('name') }),
})
builder.queryType({
  fields: (t) => ({
    workflow: t.field({
      type: WorkflowRef,
      nullable: true,
      args: { id: t.arg.id({ required: true }) },
      resolve: (_, { id }) => {
        switch (id) {
          case 'leak':
            // An ordinary error whose message holds the server's internals.
            throw new Error('pq: password authentication failed for user "area_app" (10.0.0.5:5432)')
          case 'crash': {
            // An unexpected runtime fault: a TypeError (the map has no "crash").
            const w = byId.get(String(id))!
            return { id: w.id, name: w.name }
          }
          case 'missing':
            throw new NotFoundError()
        }
        return { id: String(id), name: 'ok' }
      },
    }),
  }),
})

export const schema = builder.toSchema()
