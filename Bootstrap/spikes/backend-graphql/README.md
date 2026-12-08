Scratch projects for the "Parallel code snippets" section of [../../docs/backend/GraphQL.research.md](../../docs/backend/GraphQL.research.md).
smoke.sh <1|2|3> <base-url> runs the same checks against every stack (query/GraphiQL, mutation both branches, auth + callback).

ts-fastify-yoga-pothos/   npm ci && node --import tsx snippetN.ts            (port 4000)
nextjs-yoga-pothos/       npm ci && cp -r snippetN/app app && npx next build && PORT=4001 node .next/standalone/server.js
go-gqlgen/snippetN/       go run .                                  (port 4002)
python-strawberry-fastapi/ python -m venv .venv && .venv/bin/pip install -r requirements.txt && .venv/bin/uvicorn snippetN:app --port 4003
java-spring-graphql/snippetN/ mvn package && java -jar target/snippet-0.0.1.jar (port 4004, GraphiQL at /graphiql)
csharp-hotchocolate/, php-laravel-lighthouse/, elixir-phoenix-absinthe/: not executed (see their README.md)
