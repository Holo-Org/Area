# Plain HTTP routes

Clients talk to the server through GraphQL ([ADR-0001](adr/0001-graphql-instead-of-openapi.md)). This page
lists every HTTP route it answers, with the status codes it uses. A test fails when this list and the
server's routes differ.

Every answer carries an `X-Request-Id` header, which the server's log repeats. A route called with another
method answers `405`, and an unknown path `404`. Behind the edge an unknown path is one of the web client's
pages instead.

## `POST /graphql`

Executes one GraphQL operation of [`schema.graphql`](../server/schema.graphql).

- Authentication: optional, `Authorization: Bearer <session token>` as returned by `signIn`. A field that
  needs an account answers with the error code `UNAUTHENTICATED` without a valid one.
- Request: `application/json`, `{"query": "…", "variables": {…}, "operationName": "…"}`, at most 64 KiB.
- Response: `200` with `{"data": …, "errors": […]}`, also when the operation failed or was refused for its
  cost. An error the client may act on carries a code in `extensions.code`.
- Errors: `422` when the operation is not valid GraphQL, `400` when the body is not such a request, `413`
  when it is too large.

## `GET /graphql`

The GraphiQL page, to browse the schema and try an operation.

- Authentication: none.
- Response: `200`, `text/html`.

## `POST /csp-reports`

Receives the violations of the web client's Content-Security-Policy that browsers report. Each one is
written to the server's log.

- Authentication: none, as browsers send none.
- Request: `application/csp-report` or `application/reports+json`, at most 16 KiB.
- Response: `204`.
- Errors: `400` when the body is not such a report, `413` when it is too large, `415` for another media
  type.

## `GET /health`

Whether the server and what it depends on work, for whatever watches the installation. It answers within a
second, even when a dependency does not.

- Authentication: none. It says that a dependency fails and never why: the reason is in the server's log.
- Response: `200` when every dependency works, with the status of each one:

  ```json
  { "status": "ok", "dependencies": { "database": "ok" } }
  ```

- Errors: `503` with the same body, where `status` and each dependency that fails are `"failing"`.
