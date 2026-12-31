import { graphql } from '@/api'

export const workflowFields = graphql(`
  fragment WorkflowFields on Workflow {
    id
    name
    enabled
    lastCheckedAt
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

export const workflowOverviewFields = graphql(`
  fragment WorkflowOverviewFields on Workflow {
    id
    name
    enabled
    lastCheckedAt
    trigger {
      component
    }
    reactions {
      component
      branch
    }
    condition {
      connective
      comparisons {
        keyPath
        comparison
        value
      }
    }
    lastRun {
      id
      status
      startedAt
      branch
    }
  }
`)

export const workflowsQuery = graphql(`
  query Workflows($first: Int!, $after: ID) {
    workflows(first: $first, after: $after) {
      ...WorkflowOverviewFields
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
          ...WorkflowOverviewFields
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
          ...WorkflowOverviewFields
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

export const setWorkflowEnabledMutation = graphql(`
  mutation SetWorkflowEnabled($id: ID!, $enabled: Boolean!) {
    setWorkflowEnabled(id: $id, enabled: $enabled) {
      ... on WorkflowSaved {
        workflow {
          ...WorkflowOverviewFields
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

export const deleteWorkflowMutation = graphql(`
  mutation DeleteWorkflow($id: ID!) {
    deleteWorkflow(id: $id) {
      ... on WorkflowDeleted {
        id
      }
      ... on WorkflowNotFound {
        message
      }
    }
  }
`)

export const runsQuery = graphql(`
  query Runs($workflow: ID!, $first: Int!, $before: ID) {
    runs(workflow: $workflow, first: $first, before: $before) {
      id
      status
      startedAt
      branch
      problem {
        node
        missing
      }
    }
  }
`)

export const runQuery = graphql(`
  query Run($id: ID!) {
    run(id: $id) {
      id
      status
      nodes {
        name
        component
        branch
        state
      }
      condition {
        connective
        holds
        comparisons {
          keyPath
          comparison
          holds
        }
      }
    }
  }
`)
