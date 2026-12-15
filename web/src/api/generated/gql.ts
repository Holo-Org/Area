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
    "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) {\n      ... on Registered {\n        email\n      }\n      ... on InvalidInput {\n        field\n        reason\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": typeof types.RegisterDocument,
    "\n  mutation SignIn($input: SignInInput!) {\n    signIn(input: $input) {\n      ... on SignedIn {\n        token\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": typeof types.SignInDocument,
    "\n  mutation ConfirmEmail($code: String!) {\n    confirmEmail(code: $code) {\n      ... on EmailConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on WrongCode {\n        attemptsLeft\n      }\n    }\n  }\n": typeof types.ConfirmEmailDocument,
    "\n  mutation ResendConfirmation {\n    resendConfirmation {\n      ... on ConfirmationSent {\n        email\n      }\n      ... on AlreadyConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n    }\n  }\n": typeof types.ResendConfirmationDocument,
    "\n  mutation SignOut {\n    signOut\n  }\n": typeof types.SignOutDocument,
};
const documents: Documents = {
    "\n  query Me {\n    me {\n      id\n      username\n      email\n      emailConfirmed\n    }\n  }\n": types.MeDocument,
    "\n  mutation Register($input: RegisterInput!) {\n    register(input: $input) {\n      ... on Registered {\n        email\n      }\n      ... on InvalidInput {\n        field\n        reason\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": types.RegisterDocument,
    "\n  mutation SignIn($input: SignInInput!) {\n    signIn(input: $input) {\n      ... on SignedIn {\n        token\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n      ... on ServerBusy {\n        retryAfterSeconds\n      }\n    }\n  }\n": types.SignInDocument,
    "\n  mutation ConfirmEmail($code: String!) {\n    confirmEmail(code: $code) {\n      ... on EmailConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on WrongCode {\n        attemptsLeft\n      }\n    }\n  }\n": types.ConfirmEmailDocument,
    "\n  mutation ResendConfirmation {\n    resendConfirmation {\n      ... on ConfirmationSent {\n        email\n      }\n      ... on AlreadyConfirmed {\n        account {\n          username\n          email\n          emailConfirmed\n        }\n      }\n      ... on TooManyRequests {\n        retryAfterSeconds\n      }\n    }\n  }\n": types.ResendConfirmationDocument,
    "\n  mutation SignOut {\n    signOut\n  }\n": types.SignOutDocument,
};

/**
 * The graphql function is used to parse GraphQL queries into a document that can be used by GraphQL clients.
 */
export function graphql(source: "\n  query Me {\n    me {\n      id\n      username\n      email\n      emailConfirmed\n    }\n  }\n"): typeof import('./graphql').MeDocument;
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


export function graphql(source: string) {
  return (documents as any)[source] ?? {};
}
