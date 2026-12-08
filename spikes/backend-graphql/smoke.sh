#!/bin/bash
# usage: smoke.sh <snippet 1|2|3> <base url> [graphql path] [callback prefix]
n=$1; B=$2; P=${3:-/graphql}; CB=${4:-}
q(){ curl -s -m 20 -X POST "$B$P" -H 'content-type: application/json' -H 'accept: application/json' "$@"; echo; }
case $n in
1) q -d '{"query":"{ workflows { id name enabled nodes { id kind } } }"}'
   echo "GraphiQL (GET text/html): $(curl -s -m 20 -o /dev/null -w '%{http_code} %{content_type}' -H 'accept: text/html' "$B${GRAPHIQL_PATH:-$P}")";;
2) M='mutation($i: CreateWorkflowInput!){ createWorkflow(input:$i){ __typename ... on Workflow { id name enabled nodes { kind } } ... on ValidationError { field message } } }'
   q -d "{\"query\":\"$M\",\"variables\":{\"i\":{\"name\":\"ok\",\"nodes\":[{\"kind\":\"TRIGGER\"},{\"kind\":\"REACTION\"}]}}}"
   q -d "{\"query\":\"$M\",\"variables\":{\"i\":{\"name\":\"bad\",\"nodes\":[{\"kind\":\"REACTION\"}]}}}";;
3) q -H 'authorization: Bearer alice' -d '{"query":"{ me }"}'
   q -d '{"query":"{ me }"}'
   echo "callback: $(curl -s -m 20 "$B$CB/oauth/github/callback?code=xyz")";;
esac
