from enum import Enum

import strawberry
from fastapi import FastAPI
from strawberry.fastapi import GraphQLRouter


@strawberry.enum
class NodeKind(Enum):
    TRIGGER = "TRIGGER"
    REACTION = "REACTION"
    CONDITION = "CONDITION"


@strawberry.type
class Node:
    id: strawberry.ID
    kind: NodeKind


@strawberry.type
class Workflow:
    id: strawberry.ID
    name: str
    enabled: bool
    nodes: list[Node]


WORKFLOWS = [Workflow(id="1", name="Mail to Discord", enabled=True, nodes=[Node(id="n1", kind=NodeKind.TRIGGER)])]


@strawberry.type
class Query:
    @strawberry.field
    def workflows(self) -> list[Workflow]:
        return WORKFLOWS


app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query)), prefix="/graphql")  # GraphiQL on GET
