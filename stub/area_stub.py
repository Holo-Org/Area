# PROTOTYPE stub standing in for the AREA server (Go + gqlgen), which does
# not exist yet. It is not a GraphQL implementation: it answers the two
# fields the post-deployment check asks for, by looking for their names in
# the query text.
#
#   { version { tag commit storePath } }  the release this host runs
#   { workflowCount }                     one read-only query on PostgreSQL
import json
import os
import subprocess
from http.server import BaseHTTPRequestHandler, HTTPServer


def version():
    return {
        "tag": os.environ["AREA_TAG"],
        "commit": os.environ["AREA_COMMIT"],
        "storePath": os.path.realpath("/run/current-system"),
    }


def workflow_count():
    result = subprocess.run(
        ["psql", "-X", "-A", "-t", "-v", "ON_ERROR_STOP=1",
         "-d", os.environ["AREA_DATABASE"],
         "-c", "SELECT count(*) FROM workflows"],
        capture_output=True,
        text=True,
        # The check must not write: run the query in a read-only transaction.
        env={**os.environ, "PGOPTIONS": "-c default_transaction_read_only=on"},
    )
    if result.returncode != 0:
        raise RuntimeError(result.stderr.strip())
    return int(result.stdout.strip())


FIELDS = {"version": version, "workflowCount": workflow_count}


class Handler(BaseHTTPRequestHandler):
    def do_POST(self):
        if self.path != "/graphql":
            self.send_error(404)
            return
        length = int(self.headers.get("Content-Length", "0"))
        query = json.loads(self.rfile.read(length) or b"{}").get("query", "")
        data, errors = {}, []
        for name, resolve in FIELDS.items():
            if name in query:
                try:
                    data[name] = resolve()
                except Exception as error:
                    data[name] = None
                    errors.append({"message": str(error), "path": [name]})
        body = {"data": data}
        if errors:
            body["errors"] = errors
        payload = json.dumps(body).encode()
        self.send_response(200)
        self.send_header("Content-Type", "application/json")
        self.send_header("Content-Length", str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)


HTTPServer(("127.0.0.1", 8080), Handler).serve_forever()
