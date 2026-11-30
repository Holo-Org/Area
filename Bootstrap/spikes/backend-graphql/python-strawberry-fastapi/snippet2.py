from enum import Enum
from typing import Annotated, Union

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


@strawberry.type
class ValidationError:
    field: str
    message: str


CreateWorkflowResult = Annotated[Union[Workflow, ValidationError], strawberry.union("CreateWorkflowResult")]


@strawberry.input
class NodeInput:
    kind: NodeKind


@strawberry.input
class CreateWorkflowInput:
    name: str
    nodes: list[NodeInput]


WORKFLOWS: list[Workflow] = []


def validate(data: CreateWorkflowInput) -> ValidationError | None:
    """Domain rule (stub): a workflow needs a trigger node."""
    if any(n.kind == NodeKind.TRIGGER for n in data.nodes):
        return None
    return ValidationError(field="nodes", message="A workflow needs a trigger node")


@strawberry.type
class Query:
    @strawberry.field
    def workflows(self) -> list[Workflow]:
        return WORKFLOWS


@strawberry.type
class Mutation:
    @strawberry.mutation
    def create_workflow(self, input: CreateWorkflowInput) -> CreateWorkflowResult:
        if error := validate(input):
            return error
        wf = Workflow(
            id=strawberry.ID(str(len(WORKFLOWS) + 1)), name=input.name, enabled=False,
            nodes=[Node(id=strawberry.ID(f"n{i + 1}"), kind=n.kind) for i, n in enumerate(input.nodes)],
        )
        WORKFLOWS.append(wf)
        return wf


app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query, Mutation)), prefix="/graphql")
