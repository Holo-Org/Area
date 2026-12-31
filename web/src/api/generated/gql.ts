/* eslint-disable */
import * as types from './graphql';



/**
 * Map of all GraphQL operations in the project.
 *
 * This map has several performance disadvantages:
 * 1. It is not tree-shakeable, so it will include all operations in the project.
 * 2. It is not minifiable, so the string of a GraphQL query will be multiple times inside the bundle.
 * 3. It does not support dead code elimination, so it will add unused operations.
 *
 * Therefore it is highly recommended to use the babel or swc plugin for production.
 * Learn more about it here: https://the-guild.dev/graphql/codegen/plugins/presets/preset-client#reducing-bundle-size
 */
type Documents = {
    "\n  query Me {\n    me {\n      id\n      username\n      email\n      emailConfirmed\n    }\n  }\n": typeof types.MeDocument,
    "\n  query Catalogue($locale: Locale!) {\n    catalogue(locale: $locale) {\n      services {\n        id\n        name\n        actions {\n          id\n          name\n          description\n          parameters {\n            id\n            label\n            kind\n            required\n            acceptsKeyPaths\n            destination\n            lookedUp\n            options {\n              value\n              label\n            }\n          }\n          keys {\n            id\n            label\n            kind\n            presence\n          }\n        }\n        reactions {\n          id\n          name\n          description\n          parameters {\n            id\n            label\n            kind\n            required\n            acceptsKeyPaths\n            destination\n            lookedUp\n            options {\n              value\n              label\n            }\n          }\n          keys {\n            id\n            label\n            kind\n            presence\n          }\n        }\n      }\n      comparisons {\n        id\n        label\n        kinds\n        rightSide\n      }\n    }\n  }\n": typeof types.CatalogueDocument,
    "\n  query ParameterOptions(\n    $component: ID!\n    $parameter: ID!\n    $search: String!\n    $first: Int!\n    $locale: Locale!\n  ) {\n    parameterOptions(\n      component: $component\n      parameter: $parameter\n      search: $search\n      first: $first\n      locale: $locale\n    ) {\n      value\n      label\n    }\n  }\n": typeof types.ParameterOptionsDocument,
    "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) {\n      ... on Registered {\n        email\n      }\n      ... on InvalidInput {\n        field\n        reason\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": typeof types.RegisterDocument,
    "\n  mutation SignIn($input: SignInInput!) {\n    signIn(input: $input) {\n      ... on SignedIn {\n        token\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": typeof types.SignInDocument,
    "\n  mutation ConfirmEmail($code: String!) {\n    confirmEmail(code: $code) {\n      ... on EmailConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on WrongCode {\n        attemptsLeft\n      }\n    }\n  }\n": typeof types.ConfirmEmailDocument,
    "\n  mutation ResendConfirmation {\n    resendConfirmation {\n      ... on ConfirmationSent {\n        email\n      }\n      ... on AlreadyConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n    }\n  }\n": typeof types.ResendConfirmationDocument,
    "\n  mutation SignOut {\n    signOut\n  }\n": typeof types.SignOutDocument,
    "\n  fragment WorkflowFields on Workflow {\n    id\n    name\n    enabled\n    lastCheckedAt\n    trigger {\n      component\n      branch\n      settings {\n        parameter\n        value\n        label\n      }\n    }\n    reactions {\n      component\n      branch\n      settings {\n        parameter\n        value\n        label\n      }\n    }\n    condition {\n      connective\n      comparisons {\n        keyPath\n        comparison\n        value\n      }\n    }\n  }\n": typeof types.WorkflowFieldsFragmentDoc,
    "\n  fragment WorkflowOverviewFields on Workflow {\n    id\n    name\n    enabled\n    lastCheckedAt\n    trigger {\n      component\n    }\n    reactions {\n      component\n      branch\n    }\n    condition {\n      connective\n      comparisons {\n        keyPath\n        comparison\n        value\n      }\n    }\n    lastRun {\n      id\n      status\n      startedAt\n      branch\n    }\n  }\n": typeof types.WorkflowOverviewFieldsFragmentDoc,
    "\n  query Workflows($first: Int!, $after: ID) {\n    workflows(first: $first, after: $after) {\n      ...WorkflowOverviewFields\n    }\n  }\n": typeof types.WorkflowsDocument,
    "\n  query Workflow($id: ID!) {\n    workflow(id: $id) {\n      ...WorkflowFields\n    }\n  }\n": typeof types.WorkflowDocument,
    "\n  mutation CreateWorkflow($input: WorkflowInput!) {\n    createWorkflow(input: $input) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n    }\n  }\n": typeof types.CreateWorkflowDocument,
    "\n  mutation UpdateWorkflow($id: ID!, $input: WorkflowInput!) {\n    updateWorkflow(id: $id, input: $input) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n": typeof types.UpdateWorkflowDocument,
    "\n  mutation SetWorkflowEnabled($id: ID!, $enabled: Boolean!) {\n    setWorkflowEnabled(id: $id, enabled: $enabled) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n": typeof types.SetWorkflowEnabledDocument,
    "\n  mutation DeleteWorkflow($id: ID!) {\n    deleteWorkflow(id: $id) {\n      ... on WorkflowDeleted {\n        id\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n": typeof types.DeleteWorkflowDocument,
    "\n  query Runs($workflow: ID!, $first: Int!, $before: ID) {\n    runs(workflow: $workflow, first: $first, before: $before) {\n      id\n      status\n      startedAt\n      branch\n      problem {\n        node\n        missing\n      }\n    }\n  }\n": typeof types.RunsDocument,
    "\n  query Run($id: ID!) {\n    run(id: $id) {\n      id\n      status\n      nodes {\n        name\n        component\n        branch\n        state\n      }\n      condition {\n        connective\n        holds\n        comparisons {\n          keyPath\n          comparison\n          holds\n        }\n      }\n    }\n  }\n": typeof types.RunDocument,
};
const documents: Documents = {
    "\n  query Me {\n    me {\n      id\n      username\n      email\n      emailConfirmed\n    }\n  }\n": types.MeDocument,
    "\n  query Catalogue($locale: Locale!) {\n    catalogue(locale: $locale) {\n      services {\n        id\n        name\n        actions {\n          id\n          name\n          description\n          parameters {\n            id\n            label\n            kind\n            required\n            acceptsKeyPaths\n            destination\n            lookedUp\n            options {\n              value\n              label\n            }\n          }\n          keys {\n            id\n            label\n            kind\n            presence\n          }\n        }\n        reactions {\n          id\n          name\n          description\n          parameters {\n            id\n            label\n            kind\n            required\n            acceptsKeyPaths\n            destination\n            lookedUp\n            options {\n              value\n              label\n            }\n          }\n          keys {\n            id\n            label\n            kind\n            presence\n          }\n        }\n      }\n      comparisons {\n        id\n        label\n        kinds\n        rightSide\n      }\n    }\n  }\n": types.CatalogueDocument,
    "\n  query ParameterOptions(\n    $component: ID!\n    $parameter: ID!\n    $search: String!\n    $first: Int!\n    $locale: Locale!\n  ) {\n    parameterOptions(\n      component: $component\n      parameter: $parameter\n      search: $search\n      first: $first\n      locale: $locale\n    ) {\n      value\n      label\n    }\n  }\n": types.ParameterOptionsDocument,
    "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) {\n      ... on Registered {\n        email\n      }\n      ... on InvalidInput {\n        field\n        reason\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": types.RegisterDocument,
    "\n  mutation SignIn($input: SignInInput!) {\n    signIn(input: $input) {\n      ... on SignedIn {\n        token\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": types.SignInDocument,
    "\n  mutation ConfirmEmail($code: String!) {\n    confirmEmail(code: $code) {\n      ... on EmailConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on WrongCode {\n        attemptsLeft\n      }\n    }\n  }\n": types.ConfirmEmailDocument,
    "\n  mutation ResendConfirmation {\n    resendConfirmation {\n      ... on ConfirmationSent {\n        email\n      }\n      ... on AlreadyConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n    }\n  }\n": types.ResendConfirmationDocument,
    "\n  mutation SignOut {\n    signOut\n  }\n": types.SignOutDocument,
    "\n  fragment WorkflowFields on Workflow {\n    id\n    name\n    enabled\n    lastCheckedAt\n    trigger {\n      component\n      branch\n      settings {\n        parameter\n        value\n        label\n      }\n    }\n    reactions {\n      component\n      branch\n      settings {\n        parameter\n        value\n        label\n      }\n    }\n    condition {\n      connective\n      comparisons {\n        keyPath\n        comparison\n        value\n      }\n    }\n  }\n": types.WorkflowFieldsFragmentDoc,
    "\n  fragment WorkflowOverviewFields on Workflow {\n    id\n    name\n    enabled\n    lastCheckedAt\n    trigger {\n      component\n    }\n    reactions {\n      component\n      branch\n    }\n    condition {\n      connective\n      comparisons {\n        keyPath\n        comparison\n        value\n      }\n    }\n    lastRun {\n      id\n      status\n      startedAt\n      branch\n    }\n  }\n": types.WorkflowOverviewFieldsFragmentDoc,
    "\n  query Workflows($first: Int!, $after: ID) {\n    workflows(first: $first, after: $after) {\n      ...WorkflowOverviewFields\n    }\n  }\n": types.WorkflowsDocument,
    "\n  query Workflow($id: ID!) {\n    workflow(id: $id) {\n      ...WorkflowFields\n    }\n  }\n": types.WorkflowDocument,
    "\n  mutation CreateWorkflow($input: WorkflowInput!) {\n    createWorkflow(input: $input) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n    }\n  }\n": types.CreateWorkflowDocument,
    "\n  mutation UpdateWorkflow($id: ID!, $input: WorkflowInput!) {\n    updateWorkflow(id: $id, input: $input) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n": types.UpdateWorkflowDocument,
    "\n  mutation SetWorkflowEnabled($id: ID!, $enabled: Boolean!) {\n    setWorkflowEnabled(id: $id, enabled: $enabled) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n": types.SetWorkflowEnabledDocument,
    "\n  mutation DeleteWorkflow($id: ID!) {\n    deleteWorkflow(id: $id) {\n      ... on WorkflowDeleted {\n        id\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n": types.DeleteWorkflowDocument,
    "\n  query Runs($workflow: ID!, $first: Int!, $before: ID) {\n    runs(workflow: $workflow, first: $first, before: $before) {\n      id\n      status\n      startedAt\n      branch\n      problem {\n        node\n        missing\n      }\n    }\n  }\n": types.RunsDocument,
    "\n  query Run($id: ID!) {\n    run(id: $id) {\n      id\n      status\n      nodes {\n        name\n        component\n        branch\n        state\n      }\n      condition {\n        connective\n        holds\n        comparisons {\n          keyPath\n          comparison\n          holds\n        }\n      }\n    }\n  }\n": types.RunDocument,
};

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Me {\n    me {\n      id\n      username\n      email\n      emailConfirmed\n    }\n  }\n"): typeof import('./graphql').MeDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Catalogue($locale: Locale!) {\n    catalogue(locale: $locale) {\n      services {\n        id\n        name\n        actions {\n          id\n          name\n          description\n          parameters {\n            id\n            label\n            kind\n            required\n            acceptsKeyPaths\n            destination\n            lookedUp\n            options {\n              value\n              label\n            }\n          }\n          keys {\n            id\n            label\n            kind\n            presence\n          }\n        }\n        reactions {\n          id\n          name\n          description\n          parameters {\n            id\n            label\n            kind\n            required\n            acceptsKeyPaths\n            destination\n            lookedUp\n            options {\n              value\n              label\n            }\n          }\n          keys {\n            id\n            label\n            kind\n            presence\n          }\n        }\n      }\n      comparisons {\n        id\n        label\n        kinds\n        rightSide\n      }\n    }\n  }\n"): typeof import('./graphql').CatalogueDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query ParameterOptions(\n    $component: ID!\n    $parameter: ID!\n    $search: String!\n    $first: Int!\n    $locale: Locale!\n  ) {\n    parameterOptions(\n      component: $component\n      parameter: $parameter\n      search: $search\n      first: $first\n      locale: $locale\n    ) {\n      value\n      label\n    }\n  }\n"): typeof import('./graphql').ParameterOptionsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) {\n      ... on Registered {\n        email\n      }\n      ... on InvalidInput {\n        field\n        reason\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n"): typeof import('./graphql').RegisterDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SignIn($input: SignInInput!) {\n    signIn(input: $input) {\n      ... on SignedIn {\n        token\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n"): typeof import('./graphql').SignInDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ConfirmEmail($code: String!) {\n    confirmEmail(code: $code) {\n      ... on EmailConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on WrongCode {\n        attemptsLeft\n      }\n    }\n  }\n"): typeof import('./graphql').ConfirmEmailDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation ResendConfirmation {\n    resendConfirmation {\n      ... on ConfirmationSent {\n        email\n      }\n      ... on AlreadyConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n    }\n  }\n"): typeof import('./graphql').ResendConfirmationDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SignOut {\n    signOut\n  }\n"): typeof import('./graphql').SignOutDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WorkflowFields on Workflow {\n    id\n    name\n    enabled\n    lastCheckedAt\n    trigger {\n      component\n      branch\n      settings {\n        parameter\n        value\n        label\n      }\n    }\n    reactions {\n      component\n      branch\n      settings {\n        parameter\n        value\n        label\n      }\n    }\n    condition {\n      connective\n      comparisons {\n        keyPath\n        comparison\n        value\n      }\n    }\n  }\n"): typeof import('./graphql').WorkflowFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  fragment WorkflowOverviewFields on Workflow {\n    id\n    name\n    enabled\n    lastCheckedAt\n    trigger {\n      component\n    }\n    reactions {\n      component\n      branch\n    }\n    condition {\n      connective\n      comparisons {\n        keyPath\n        comparison\n        value\n      }\n    }\n    lastRun {\n      id\n      status\n      startedAt\n      branch\n    }\n  }\n"): typeof import('./graphql').WorkflowOverviewFieldsFragmentDoc;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Workflows($first: Int!, $after: ID) {\n    workflows(first: $first, after: $after) {\n      ...WorkflowOverviewFields\n    }\n  }\n"): typeof import('./graphql').WorkflowsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Workflow($id: ID!) {\n    workflow(id: $id) {\n      ...WorkflowFields\n    }\n  }\n"): typeof import('./graphql').WorkflowDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation CreateWorkflow($input: WorkflowInput!) {\n    createWorkflow(input: $input) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n    }\n  }\n"): typeof import('./graphql').CreateWorkflowDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation UpdateWorkflow($id: ID!, $input: WorkflowInput!) {\n    updateWorkflow(id: $id, input: $input) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n"): typeof import('./graphql').UpdateWorkflowDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation SetWorkflowEnabled($id: ID!, $enabled: Boolean!) {\n    setWorkflowEnabled(id: $id, enabled: $enabled) {\n      ... on WorkflowSaved {\n        workflow {\n          ...WorkflowOverviewFields\n        }\n      }\n      ... on InvalidWorkflow {\n        errors {\n          code\n          path\n          message\n        }\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n"): typeof import('./graphql').SetWorkflowEnabledDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  mutation DeleteWorkflow($id: ID!) {\n    deleteWorkflow(id: $id) {\n      ... on WorkflowDeleted {\n        id\n      }\n      ... on WorkflowNotFound {\n        message\n      }\n    }\n  }\n"): typeof import('./graphql').DeleteWorkflowDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Runs($workflow: ID!, $first: Int!, $before: ID) {\n    runs(workflow: $workflow, first: $first, before: $before) {\n      id\n      status\n      startedAt\n      branch\n      problem {\n        node\n        missing\n      }\n    }\n  }\n"): typeof import('./graphql').RunsDocument;
/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Run($id: ID!) {\n    run(id: $id) {\n      id\n      status\n      nodes {\n        name\n        component\n        branch\n        state\n      }\n      condition {\n        connective\n        holds\n        comparisons {\n          keyPath\n          comparison\n          holds\n        }\n      }\n    }\n  }\n"): typeof import('./graphql').RunDocument;


export function graphql(source: string) {
  return (documents as any)[source] ?? {};
}
