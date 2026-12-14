/* eslint-disable */
import type { DocumentTypeDecoration } from '@graphql-typed-document-node/core';
/** Internal type. DO NOT USE DIRECTLY. */
type Exact<T extends { [key: string]: unknown }> = { [K in keyof T]: T[K] };
/** Internal type. DO NOT USE DIRECTLY. */
export type Incremental<T> = T | { [P in keyof T]?: P extends ' $fragmentName' | '__typename' ? T[P] : never };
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

export type RegisterInput = {
  email: string;
  password: string;
  username: string;
};

export type SignInInput = {
  /** A username, or the confirmed address of the account. */
  login: string;
  password: string;
};

export type MeQueryVariables = Exact<{ [key: string]: never; }>;


export type MeQuery = { __typename: 'Query', me: { __typename: 'Account', id: string, username: string, email: string, emailConfirmed: boolean } | null };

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