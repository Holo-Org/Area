import { graphql } from '@/api'

export const registerMutation = graphql(`
  mutation Register($input: RegisterInput!) {
    register(input: $input) {
      ... on Registered {
        email
      }
      ... on InvalidInput {
        field
        reason
      }
      ... on TooManyRequests {
        retryAfterSeconds
      }
      ... on ServerBusy {
        retryAfterSeconds
      }
    }
  }
`)

export const signInMutation = graphql(`
  mutation SignIn($input: SignInInput!) {
    signIn(input: $input) {
      ... on SignedIn {
        token
        account {
          username
          email
          emailConfirmed
        }
      }
      ... on TooManyRequests {
        retryAfterSeconds
      }
      ... on ServerBusy {
        retryAfterSeconds
      }
    }
  }
`)

export const confirmEmailMutation = graphql(`
  mutation ConfirmEmail($code: String!) {
    confirmEmail(code: $code) {
      ... on EmailConfirmed {
        account {
          username
          email
          emailConfirmed
        }
      }
      ... on WrongCode {
        attemptsLeft
      }
    }
  }
`)

export const resendConfirmationMutation = graphql(`
  mutation ResendConfirmation {
    resendConfirmation {
      ... on ConfirmationSent {
        email
      }
      ... on AlreadyConfirmed {
        account {
          username
          email
          emailConfirmed
        }
      }
      ... on TooManyRequests {
        retryAfterSeconds
      }
    }
  }
`)

export const signOutMutation = graphql(`
  mutation SignOut {
    signOut
  }
`)
