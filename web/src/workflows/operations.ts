import { graphql } from '@/api'

export const workflowFields = graphql(`
  fragment WorkflowFields on Workflow {
    id
    name
    enabled
    trigger {
      component
      branch
      settings {
        parameter
        value
        label
      }
    }
    reactions {
      component
      branch
      settings {
        parameter
        value
        label
      }
    }
    condition {
      connective
      comparisons {
        keyPath
        comparison
        value
      }
    }
  }
`)

export const workflowsQuery = graphql(`
  query Workflows($first: Int!, $after: ID) {
    workflows(first: $first, after: $after) {
      ...WorkflowFields
    }
  }
`)

export const workflowQuery = graphql(`
  query Workflow($id: ID!) {
    workflow(id: $id) {
      ...WorkflowFields
    }
  }
`)

export const createWorkflowMutation = graphql(`
  mutation CreateWorkflow($input: WorkflowInput!) {
    createWorkflow(input: $input) {
      ... on WorkflowSaved {
        workflow {
          ...WorkflowFields
        }
      }
      ... on InvalidWorkflow {
        errors {
          code
          path
          message
        }
      }
    }
  }
`)

export const updateWorkflowMutation = graphql(`
  mutation UpdateWorkflow($id: ID!, $input: WorkflowInput!) {
    updateWorkflow(id: $id, input: $input) {
      ... on WorkflowSaved {
        workflow {
          ...WorkflowFields
        }
      }
      ... on InvalidWorkflow {
        errors {
          code
          path
          message
        }
      }
      ... on WorkflowNotFound {
        message
      }
    }
  }
`)
