from typing import Optional

import strawberry
from graphql import GraphQLError


@strawberry.type
class Workflow:
    id: strawberry.ID
    name: str


class NotFoundError(GraphQLError):
    """The expected, typed error the client must see."""

    def __init__(self) -> None:
        super().__init__("workflow not found", extensions={"code": "NOT_FOUND"})


WORKFLOWS: dict[str, Workflow] = {}  # empty: no database in this prototype


@strawberry.type
class Query:
    @strawberry.field
    def workflow(self, id: strawberry.ID) -> Optional[Workflow]:
        if id == "leak":
            # An ordinary error whose message holds the server's internals.
            raise Exception('pq: password authentication failed for user "area_app" (10.0.0.5:5432)')
        if id == "crash":
            # An unexpected runtime fault: an AttributeError (the dict has no "crash").
            w = WORKFLOWS.get(id)
            return Workflow(id=w.id, name=w.name)
        if id == "missing":
            raise NotFoundError()
        return Workflow(id=id, name="ok")
