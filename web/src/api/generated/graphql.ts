/* eslint-disable */
import type { DocumentTypeDecoration } from '@graphql-typed-document-node/core';
/** Internal type. DO NOT USE DIRECTLY. */
type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
/** Internal type. DO NOT USE DIRECTLY. */
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
export type Branch =
  | 'ELSE'
  | 'THEN';

export type ComparisonInput = {
  comparison: string;
  keyPath: string;
  value?: string | null | undefined;
};

export type ConditionInput = {
  comparisons: Array<ComparisonInput>;
  connective: Connective;
  else?: Array<NodeInput>;
  then?: Array<NodeInput>;
};

/** Whether all the comparisons of a condition must hold, or any of them. */
export type Connective =
  | 'ALL'
  | 'ANY';

export type InputField =
  | 'EMAIL'
  | 'PASSWORD'
  | 'USERNAME';

export type InputReason =
  | 'COMMON_PASSWORD'
  | 'CONTAINS_USERNAME'
  | 'INVALID_FORMAT'
  | 'TOO_LONG'
  | 'TOO_SHORT';

/**
 * The type of a value. A client that meets a kind it does not know shows the value
 * as unsupported.
 */
export type Kind =
  | 'BOOLEAN'
  | 'CHOICE'
  | 'DATE'
  | 'DATETIME'
  | 'FILE'
  | 'LONG_TEXT'
  | 'NUMBER'
  | 'TEXT'
  | 'URL';

/** The languages the labels and descriptions of the catalogue come in. */
export type Locale =
  | 'EN'
  | 'FR';

export type NodeInput = {
  /** The identifier of an Action for the trigger, of a REAction otherwise. */
  component: string;
  settings?: Array<SettingInput>;
};

/** Whether a node publishes a key every time it runs, or only sometimes. */
export type Presence =
  | 'ALWAYS'
  | 'MAYBE';

export type RegisterInput = {
  email: string;
  password: string;
  username: string;
};

/** What a comparison takes after the key path. */
export type RightSide =
  /** A number counted in one of the comparison's units. */
  | 'AMOUNT'
  /** Nothing. */
  | 'NONE'
  /** One of the options the key path declares. */
  | 'OPTION'
  /** A literal of the key path's kind; for a URL or a long text, any text. */
  | 'SAME_KIND';

export type RunNodeState =
  | 'DONE'
  | 'FAILED'
  /** The run has not come to it, or ended before it. */
  | 'NOT_REACHED'
  /** It is in the branch that the condition did not choose. */
  | 'SKIPPED'
  | 'STOPPED';

export type RunStatus =
  /** A service did not do what a reaction asked. */
  | 'FAILED'
  | 'RUNNING'
  /** A value a reaction needs had not been published. Trying again would stop the same way. */
  | 'STOPPED'
  /** Also when the chosen branch holds no reaction. */
  | 'SUCCEEDED';

export type SettingInput = {
  /** Required with the value of a looked-up choice, and ignored for any other parameter. */
  label?: string | null | undefined;
  parameter: string;
  value: string;
};

export type SignInInput = {
  /** A username, or the confirmed address of the account. */
  login: string;
  password: string;
};

/**
 * The rule a workflow breaks. A client that meets a code it does not know shows the
 * message.
 */
export type WorkflowErrorCode =
  | 'BOTH_BRANCHES_EMPTY'
  | 'COMPARISON_COUNT'
  | 'COMPARISON_KIND'
  | 'DUPLICATE_PARAMETER'
  | 'EMPTY_VALUE'
  | 'INVALID_CHARACTER'
  | 'INVALID_KEY_PATH'
  | 'KEY_PATH_NOT_ACCEPTED'
  | 'KIND_MISMATCH'
  | 'LABEL_REQUIRED'
  | 'LEFT_SIDE'
  | 'NAME_REQUIRED'
  | 'NAME_TOO_LONG'
  | 'NOT_UPSTREAM'
  | 'NO_REACTION'
  | 'OPTIONAL_NOT_ALLOWED'
  /** A required parameter of an enabled workflow, or of one to enable, is empty. */
  | 'PARAMETER_REQUIRED'
  /**
   * The service refuses a value for the owner, such as a channel they cannot write
   * in. Checked once every required parameter of the node is set.
   */
  | 'SETTING_REFUSED'
  | 'TOO_MANY_NODES'
  | 'UNKNOWN_COMPARISON'
  | 'UNKNOWN_COMPONENT'
  | 'UNKNOWN_CONNECTIVE'
  | 'UNKNOWN_KEY'
  | 'UNKNOWN_PARAMETER'
  | 'VALUE_NOT_ALLOWED'
  | 'VALUE_REQUIRED';

/**
 * A workflow as its owner built it. It may be saved with required parameters still
 * empty, unless it is enabled.
 */
export type WorkflowInput = {
  condition?: ConditionInput | null | undefined;
  /** At most 100 characters once the spaces around it are removed, and not empty. */
  name: string;
  /** The reactions before the condition, or all of them when there is none. */
  reactions?: Array<NodeInput>;
  trigger: NodeInput;
};

export type MeQueryVariables = Exact<{ [key: string]: never; }>;


export type MeQuery = { __typename: 'Query', me: { __typename: 'Account', id: string, username: string, email: string, emailConfirmed: boolean } | null };

export type CatalogueQueryVariables = Exact<{
  locale: Locale;
}>;


export type CatalogueQuery = { __typename: 'Query', catalogue: { __typename: 'Catalogue', services: Array<{ __typename: 'Service', id: string, name: string, actions: Array<{ __typename: 'Action', id: string, name: string, description: string, parameters: Array<{ __typename: 'Parameter', id: string, label: string, kind: Kind, required: boolean, acceptsKeyPaths: boolean, destination: boolean, lookedUp: boolean, options: Array<{ __typename: 'Option', value: string, label: string }> }>, keys: Array<{ __typename: 'Key', id: string, label: string, kind: Kind, presence: Presence }> }>, reactions: Array<{ __typename: 'REAction', id: string, name: string, description: string, parameters: Array<{ __typename: 'Parameter', id: string, label: string, kind: Kind, required: boolean, acceptsKeyPaths: boolean, destination: boolean, lookedUp: boolean, options: Array<{ __typename: 'Option', value: string, label: string }> }>, keys: Array<{ __typename: 'Key', id: string, label: string, kind: Kind, presence: Presence }> }> }>, comparisons: Array<{ __typename: 'Comparison', id: string, label: string, kinds: Array<Kind>, rightSide: RightSide }> } };

export type ParameterOptionsQueryVariables = Exact<{
  component: string;
  parameter: string;
  search: string;
  first: number;
  locale: Locale;
}>;


export type ParameterOptionsQuery = { __typename: 'Query', parameterOptions: Array<{ __typename: 'Option', value: string, label: string }> };

export type RegisterMutationVariables = Exact<{
  input: RegisterInput;
}>;


export type RegisterMutation = { __typename: 'Mutation', register:
    | { __typename: 'InvalidInput', field: InputField, reason: InputReason }
    | { __typename: 'Registered', email: string }
    | { __typename: 'ServerBusy', retryAfterSeconds: number }
    | { __typename: 'TooManyRequests', retryAfterSeconds: number }
    | { __typename: 'UsernameTaken' }
   };

export type SignInMutationVariables = Exact<{
  input: SignInInput;
}>;


export type SignInMutation = { __typename: 'Mutation', signIn:
    | { __typename: 'InvalidCredentials' }
    | { __typename: 'ServerBusy', retryAfterSeconds: number }
    | { __typename: 'SignedIn', token: string, account: { __typename: 'Account', username: string, email: string, emailConfirmed: boolean } }
    | { __typename: 'TooManyRequests', retryAfterSeconds: number }
   };

export type ConfirmEmailMutationVariables = Exact<{
  code: string;
}>;


export type ConfirmEmailMutation = { __typename: 'Mutation', confirmEmail:
    | { __typename: 'CodeExpired' }
    | { __typename: 'EmailConfirmed', account: { __typename: 'Account', username: string, email: string, emailConfirmed: boolean } }
    | { __typename: 'WrongCode', attemptsLeft: number }
   };

export type ResendConfirmationMutationVariables = Exact<{ [key: string]: never; }>;


export type ResendConfirmationMutation = { __typename: 'Mutation', resendConfirmation:
    | { __typename: 'AlreadyConfirmed', account: { __typename: 'Account', username: string, email: string, emailConfirmed: boolean } }
    | { __typename: 'ConfirmationSent', email: string }
    | { __typename: 'TooManyRequests', retryAfterSeconds: number }
   };

export type SignOutMutationVariables = Exact<{ [key: string]: never; }>;


export type SignOutMutation = { __typename: 'Mutation', signOut: boolean };

export type WorkflowFieldsFragment = { __typename: 'Workflow', id: string, name: string, enabled: boolean, lastCheckedAt: string | null, trigger: { __typename: 'WorkflowNode', component: string, branch: Branch | null, settings: Array<{ __typename: 'Setting', parameter: string, value: string, label: string | null }> }, reactions: Array<{ __typename: 'WorkflowNode', component: string, branch: Branch | null, settings: Array<{ __typename: 'Setting', parameter: string, value: string, label: string | null }> }>, condition: { __typename: 'Condition', connective: Connective, comparisons: Array<{ __typename: 'ConditionComparison', keyPath: string, comparison: string, value: string | null }> } | null };

export type WorkflowOverviewFieldsFragment = { __typename: 'Workflow', id: string, name: string, enabled: boolean, lastCheckedAt: string | null, trigger: { __typename: 'WorkflowNode', component: string }, reactions: Array<{ __typename: 'WorkflowNode', component: string, branch: Branch | null }>, condition: { __typename: 'Condition', connective: Connective, comparisons: Array<{ __typename: 'ConditionComparison', keyPath: string, comparison: string, value: string | null }> } | null, lastRun: { __typename: 'Run', id: string, status: RunStatus, startedAt: string, branch: Branch | null } | null };

export type WorkflowsQueryVariables = Exact<{
  first: number;
  after?: string | null | undefined;
}>;


export type WorkflowsQuery = { __typename: 'Query', workflows: Array<{ __typename: 'Workflow', id: string, name: string, enabled: boolean, lastCheckedAt: string | null, trigger: { __typename: 'WorkflowNode', component: string }, reactions: Array<{ __typename: 'WorkflowNode', component: string, branch: Branch | null }>, condition: { __typename: 'Condition', connective: Connective, comparisons: Array<{ __typename: 'ConditionComparison', keyPath: string, comparison: string, value: string | null }> } | null, lastRun: { __typename: 'Run', id: string, status: RunStatus, startedAt: string, branch: Branch | null } | null }> };

export type WorkflowQueryVariables = Exact<{
  id: string;
}>;


export type WorkflowQuery = { __typename: 'Query', workflow: { __typename: 'Workflow', id: string, name: string, enabled: boolean, lastCheckedAt: string | null, trigger: { __typename: 'WorkflowNode', component: string, branch: Branch | null, settings: Array<{ __typename: 'Setting', parameter: string, value: string, label: string | null }> }, reactions: Array<{ __typename: 'WorkflowNode', component: string, branch: Branch | null, settings: Array<{ __typename: 'Setting', parameter: string, value: string, label: string | null }> }>, condition: { __typename: 'Condition', connective: Connective, comparisons: Array<{ __typename: 'ConditionComparison', keyPath: string, comparison: string, value: string | null }> } | null } | null };

export type CreateWorkflowMutationVariables = Exact<{
  input: WorkflowInput;
}>;


export type CreateWorkflowMutation = { __typename: 'Mutation', createWorkflow:
    | { __typename: 'InvalidWorkflow', errors: Array<{ __typename: 'WorkflowError', code: WorkflowErrorCode, path: string, message: string }> }
    | { __typename: 'WorkflowSaved', workflow: { __typename: 'Workflow', id: string, name: string, enabled: boolean, lastCheckedAt: string | null, trigger: { __typename: 'WorkflowNode', component: string }, reactions: Array<{ __typename: 'WorkflowNode', component: string, branch: Branch | null }>, condition: { __typename: 'Condition', connective: Connective, comparisons: Array<{ __typename: 'ConditionComparison', keyPath: string, comparison: string, value: string | null }> } | null, lastRun: { __typename: 'Run', id: string, status: RunStatus, startedAt: string, branch: Branch | null } | null } }
   };

export type UpdateWorkflowMutationVariables = Exact<{
  id: string;
  input: WorkflowInput;
}>;


export type UpdateWorkflowMutation = { __typename: 'Mutation', updateWorkflow:
    | { __typename: 'InvalidWorkflow', errors: Array<{ __typename: 'WorkflowError', code: WorkflowErrorCode, path: string, message: string }> }
    | { __typename: 'WorkflowNotFound', message: string }
    | { __typename: 'WorkflowSaved', workflow: { __typename: 'Workflow', id: string, name: string, enabled: boolean, lastCheckedAt: string | null, trigger: { __typename: 'WorkflowNode', component: string }, reactions: Array<{ __typename: 'WorkflowNode', component: string, branch: Branch | null }>, condition: { __typename: 'Condition', connective: Connective, comparisons: Array<{ __typename: 'ConditionComparison', keyPath: string, comparison: string, value: string | null }> } | null, lastRun: { __typename: 'Run', id: string, status: RunStatus, startedAt: string, branch: Branch | null } | null } }
   };

export type SetWorkflowEnabledMutationVariables = Exact<{
  id: string;
  enabled: boolean;
}>;


export type SetWorkflowEnabledMutation = { __typename: 'Mutation', setWorkflowEnabled:
    | { __typename: 'InvalidWorkflow', errors: Array<{ __typename: 'WorkflowError', code: WorkflowErrorCode, path: string, message: string }> }
    | { __typename: 'WorkflowNotFound', message: string }
    | { __typename: 'WorkflowSaved', workflow: { __typename: 'Workflow', id: string, name: string, enabled: boolean, lastCheckedAt: string | null, trigger: { __typename: 'WorkflowNode', component: string }, reactions: Array<{ __typename: 'WorkflowNode', component: string, branch: Branch | null }>, condition: { __typename: 'Condition', connective: Connective, comparisons: Array<{ __typename: 'ConditionComparison', keyPath: string, comparison: string, value: string | null }> } | null, lastRun: { __typename: 'Run', id: string, status: RunStatus, startedAt: string, branch: Branch | null } | null } }
   };

export type DeleteWorkflowMutationVariables = Exact<{
  id: string;
}>;


export type DeleteWorkflowMutation = { __typename: 'Mutation', deleteWorkflow:
    | { __typename: 'WorkflowDeleted', id: string }
    | { __typename: 'WorkflowNotFound', message: string }
   };

export type RunsQueryVariables = Exact<{
  workflow: string;
  first: number;
  before?: string | null | undefined;
}>;


export type RunsQuery = { __typename: 'Query', runs: Array<{ __typename: 'Run', id: string, status: RunStatus, startedAt: string, branch: Branch | null, problem: { __typename: 'RunProblem', node: string | null, missing: string | null } | null }> };

export type RunQueryVariables = Exact<{
  id: string;
}>;


export type RunQuery = { __typename: 'Query', run: { __typename: 'Run', id: string, status: RunStatus, nodes: Array<{ __typename: 'RunNode', name: string, component: string, branch: Branch | null, state: RunNodeState }>, condition: { __typename: 'RunCondition', connective: Connective, holds: boolean, comparisons: Array<{ __typename: 'RunComparison', keyPath: string, comparison: string, holds: boolean }> } | null } | null };

export class TypedDocumentString<TResult, TVariables>
  extends String
  implements DocumentTypeDecoration<TResult, TVariables>
{
  __apiType?: NonNullable<DocumentTypeDecoration<TResult, TVariables>['__apiType']>;
  private value: string;
  public __meta__?: Record<string, any> | undefined;

  constructor(value: string, __meta__?: Record<string, any> | undefined) {
    super(value);
    this.value = value;
    this.__meta__ = __meta__;
  }

  override toString(): string & DocumentTypeDecoration<TResult, TVariables> {
    return this.value;
  }
}
export const WorkflowFieldsFragmentDoc = new TypedDocumentString(`
    fragment WorkflowFields on Workflow {
  __typename
  id
  name
  enabled
  lastCheckedAt
  trigger {
    __typename
    component
    branch
    settings {
      __typename
      parameter
      value
      label
    }
  }
  reactions {
    __typename
    component
    branch
    settings {
      __typename
      parameter
      value
      label
    }
  }
  condition {
    __typename
    connective
    comparisons {
      __typename
      keyPath
      comparison
      value
    }
  }
}
    `, {"fragmentName":"WorkflowFields"}) as unknown as TypedDocumentString<WorkflowFieldsFragment, unknown>;
export const WorkflowOverviewFieldsFragmentDoc = new TypedDocumentString(`
    fragment WorkflowOverviewFields on Workflow {
  __typename
  id
  name
  enabled
  lastCheckedAt
  trigger {
    __typename
    component
  }
  reactions {
    __typename
    component
    branch
  }
  condition {
    __typename
    connective
    comparisons {
      __typename
      keyPath
      comparison
      value
    }
  }
  lastRun {
    __typename
    id
    status
    startedAt
    branch
  }
}
    `, {"fragmentName":"WorkflowOverviewFields"}) as unknown as TypedDocumentString<WorkflowOverviewFieldsFragment, unknown>;
export const MeDocument = new TypedDocumentString(`
    query Me {
  __typename
  me {
    __typename
    id
    username
    email
    emailConfirmed
  }
}
    `) as unknown as TypedDocumentString<MeQuery, MeQueryVariables>;
export const CatalogueDocument = new TypedDocumentString(`
    query Catalogue($locale: Locale!) {
  __typename
  catalogue(locale: $locale) {
    __typename
    services {
      __typename
      id
      name
      actions {
        __typename
        id
        name
        description
        parameters {
          __typename
          id
          label
          kind
          required
          acceptsKeyPaths
          destination
          lookedUp
          options {
            __typename
            value
            label
          }
        }
        keys {
          __typename
          id
          label
          kind
          presence
        }
      }
      reactions {
        __typename
        id
        name
        description
        parameters {
          __typename
          id
          label
          kind
          required
          acceptsKeyPaths
          destination
          lookedUp
          options {
            __typename
            value
            label
          }
        }
        keys {
          __typename
          id
          label
          kind
          presence
        }
      }
    }
    comparisons {
      __typename
      id
      label
      kinds
      rightSide
    }
  }
}
    `) as unknown as TypedDocumentString<CatalogueQuery, CatalogueQueryVariables>;
export const ParameterOptionsDocument = new TypedDocumentString(`
    query ParameterOptions($component: ID!, $parameter: ID!, $search: String!, $first: Int!, $locale: Locale!) {
  __typename
  parameterOptions(
    component: $component
    parameter: $parameter
    search: $search
    first: $first
    locale: $locale
  ) {
    __typename
    value
    label
  }
}
    `) as unknown as TypedDocumentString<ParameterOptionsQuery, ParameterOptionsQueryVariables>;
export const RegisterDocument = new TypedDocumentString(`
    mutation Register($input: RegisterInput!) {
  __typename
  register(input: $input) {
    __typename
    ... on Registered {
      __typename
      email
    }
    ... on InvalidInput {
      __typename
      field
      reason
    }
    ... on TooManyRequests {
      __typename
      retryAfterSeconds
    }
    ... on ServerBusy {
      __typename
      retryAfterSeconds
    }
  }
}
    `) as unknown as TypedDocumentString<RegisterMutation, RegisterMutationVariables>;
export const SignInDocument = new TypedDocumentString(`
    mutation SignIn($input: SignInInput!) {
  __typename
  signIn(input: $input) {
    __typename
    ... on SignedIn {
      __typename
      token
      account {
        __typename
        username
        email
        emailConfirmed
      }
    }
    ... on TooManyRequests {
      __typename
      retryAfterSeconds
    }
    ... on ServerBusy {
      __typename
      retryAfterSeconds
    }
  }
}
    `) as unknown as TypedDocumentString<SignInMutation, SignInMutationVariables>;
export const ConfirmEmailDocument = new TypedDocumentString(`
    mutation ConfirmEmail($code: String!) {
  __typename
  confirmEmail(code: $code) {
    __typename
    ... on EmailConfirmed {
      __typename
      account {
        __typename
        username
        email
        emailConfirmed
      }
    }
    ... on WrongCode {
      __typename
      attemptsLeft
    }
  }
}
    `) as unknown as TypedDocumentString<ConfirmEmailMutation, ConfirmEmailMutationVariables>;
export const ResendConfirmationDocument = new TypedDocumentString(`
    mutation ResendConfirmation {
  __typename
  resendConfirmation {
    __typename
    ... on ConfirmationSent {
      __typename
      email
    }
    ... on AlreadyConfirmed {
      __typename
      account {
        __typename
        username
        email
        emailConfirmed
      }
    }
    ... on TooManyRequests {
      __typename
      retryAfterSeconds
    }
  }
}
    `) as unknown as TypedDocumentString<ResendConfirmationMutation, ResendConfirmationMutationVariables>;
export const SignOutDocument = new TypedDocumentString(`
    mutation SignOut {
  __typename
  signOut
}
    `) as unknown as TypedDocumentString<SignOutMutation, SignOutMutationVariables>;
export const WorkflowsDocument = new TypedDocumentString(`
    query Workflows($first: Int!, $after: ID) {
  __typename
  workflows(first: $first, after: $after) {
    __typename
    ...WorkflowOverviewFields
  }
}
    fragment WorkflowOverviewFields on Workflow {
  __typename
  id
  name
  enabled
  lastCheckedAt
  trigger {
    __typename
    component
  }
  reactions {
    __typename
    component
    branch
  }
  condition {
    __typename
    connective
    comparisons {
      __typename
      keyPath
      comparison
      value
    }
  }
  lastRun {
    __typename
    id
    status
    startedAt
    branch
  }
}`) as unknown as TypedDocumentString<WorkflowsQuery, WorkflowsQueryVariables>;
export const WorkflowDocument = new TypedDocumentString(`
    query Workflow($id: ID!) {
  __typename
  workflow(id: $id) {
    __typename
    ...WorkflowFields
  }
}
    fragment WorkflowFields on Workflow {
  __typename
  id
  name
  enabled
  lastCheckedAt
  trigger {
    __typename
    component
    branch
    settings {
      __typename
      parameter
      value
      label
    }
  }
  reactions {
    __typename
    component
    branch
    settings {
      __typename
      parameter
      value
      label
    }
  }
  condition {
    __typename
    connective
    comparisons {
      __typename
      keyPath
      comparison
      value
    }
  }
}`) as unknown as TypedDocumentString<WorkflowQuery, WorkflowQueryVariables>;
export const CreateWorkflowDocument = new TypedDocumentString(`
    mutation CreateWorkflow($input: WorkflowInput!) {
  __typename
  createWorkflow(input: $input) {
    __typename
    ... on WorkflowSaved {
      __typename
      workflow {
        __typename
        ...WorkflowOverviewFields
      }
    }
    ... on InvalidWorkflow {
      __typename
      errors {
        __typename
        code
        path
        message
      }
    }
  }
}
    fragment WorkflowOverviewFields on Workflow {
  __typename
  id
  name
  enabled
  lastCheckedAt
  trigger {
    __typename
    component
  }
  reactions {
    __typename
    component
    branch
  }
  condition {
    __typename
    connective
    comparisons {
      __typename
      keyPath
      comparison
      value
    }
  }
  lastRun {
    __typename
    id
    status
    startedAt
    branch
  }
}`) as unknown as TypedDocumentString<CreateWorkflowMutation, CreateWorkflowMutationVariables>;
export const UpdateWorkflowDocument = new TypedDocumentString(`
    mutation UpdateWorkflow($id: ID!, $input: WorkflowInput!) {
  __typename
  updateWorkflow(id: $id, input: $input) {
    __typename
    ... on WorkflowSaved {
      __typename
      workflow {
        __typename
        ...WorkflowOverviewFields
      }
    }
    ... on InvalidWorkflow {
      __typename
      errors {
        __typename
        code
        path
        message
      }
    }
    ... on WorkflowNotFound {
      __typename
      message
    }
  }
}
    fragment WorkflowOverviewFields on Workflow {
  __typename
  id
  name
  enabled
  lastCheckedAt
  trigger {
    __typename
    component
  }
  reactions {
    __typename
    component
    branch
  }
  condition {
    __typename
    connective
    comparisons {
      __typename
      keyPath
      comparison
      value
    }
  }
  lastRun {
    __typename
    id
    status
    startedAt
    branch
  }
}`) as unknown as TypedDocumentString<UpdateWorkflowMutation, UpdateWorkflowMutationVariables>;
export const SetWorkflowEnabledDocument = new TypedDocumentString(`
    mutation SetWorkflowEnabled($id: ID!, $enabled: Boolean!) {
  __typename
  setWorkflowEnabled(id: $id, enabled: $enabled) {
    __typename
    ... on WorkflowSaved {
      __typename
      workflow {
        __typename
        ...WorkflowOverviewFields
      }
    }
    ... on InvalidWorkflow {
      __typename
      errors {
        __typename
        code
        path
        message
      }
    }
    ... on WorkflowNotFound {
      __typename
      message
    }
  }
}
    fragment WorkflowOverviewFields on Workflow {
  __typename
  id
  name
  enabled
  lastCheckedAt
  trigger {
    __typename
    component
  }
  reactions {
    __typename
    component
    branch
  }
  condition {
    __typename
    connective
    comparisons {
      __typename
      keyPath
      comparison
      value
    }
  }
  lastRun {
    __typename
    id
    status
    startedAt
    branch
  }
}`) as unknown as TypedDocumentString<SetWorkflowEnabledMutation, SetWorkflowEnabledMutationVariables>;
export const DeleteWorkflowDocument = new TypedDocumentString(`
    mutation DeleteWorkflow($id: ID!) {
  __typename
  deleteWorkflow(id: $id) {
    __typename
    ... on WorkflowDeleted {
      __typename
      id
    }
    ... on WorkflowNotFound {
      __typename
      message
    }
  }
}
    `) as unknown as TypedDocumentString<DeleteWorkflowMutation, DeleteWorkflowMutationVariables>;
export const RunsDocument = new TypedDocumentString(`
    query Runs($workflow: ID!, $first: Int!, $before: ID) {
  __typename
  runs(workflow: $workflow, first: $first, before: $before) {
    __typename
    id
    status
    startedAt
    branch
    problem {
      __typename
      node
      missing
    }
  }
}
    `) as unknown as TypedDocumentString<RunsQuery, RunsQueryVariables>;
export const RunDocument = new TypedDocumentString(`
    query Run($id: ID!) {
  __typename
  run(id: $id) {
    __typename
    id
    status
    nodes {
      __typename
      name
      component
      branch
      state
    }
    condition {
      __typename
      connective
      holds
      comparisons {
        __typename
        keyPath
        comparison
        holds
      }
    }
  }
}
    `) as unknown as TypedDocumentString<RunQuery, RunQueryVariables>;