import { graphql } from '@/api'

export const catalogueQuery = graphql(`
  query Catalogue($locale: Locale!) {
    catalogue(locale: $locale) {
      services {
        id
        name
        actions {
          id
          name
          description
          parameters {
            id
            label
            kind
            required
            acceptsKeyPaths
            destination
            lookedUp
            options {
              value
              label
            }
          }
          keys {
            id
            label
            kind
            presence
          }
        }
        reactions {
          id
          name
          description
          parameters {
            id
            label
            kind
            required
            acceptsKeyPaths
            destination
            lookedUp
            options {
              value
              label
            }
          }
          keys {
            id
            label
            kind
            presence
          }
        }
      }
      comparisons {
        id
        label
        kinds
        rightSide
      }
    }
  }
`)

export const parameterOptionsQuery = graphql(`
  query ParameterOptions(
    $component: ID!
    $parameter: ID!
    $search: String!
    $first: Int!
    $locale: Locale!
  ) {
    parameterOptions(
      component: $component
      parameter: $parameter
      search: $search
      first: $first
      locale: $locale
    ) {
      value
      label
    }
  }
`)
