from dataclasses import dataclass

import strawberry
from fastapi import Depends, FastAPI, Request
from strawberry.fastapi import BaseContext, GraphQLRouter


@dataclass
class User:
    id: str


def current_user(request: Request) -> User | None:
    """FastAPI dependency: reads the bearer token. Stub: a real app verifies it."""
    auth = request.headers.get("authorization", "")
    return User(id=auth.removeprefix("Bearer ")) if auth.startswith("Bearer ") else None


@dataclass
class Context(BaseContext):
    user: User | None


async def get_context(user: User | None = Depends(current_user)) -> Context:
    return Context(user=user)


@strawberry.type
class Query:
    @strawberry.field
    def me(self, info: strawberry.Info[Context, None]) -> str | None:
        return info.context.user.id if info.context.user else None


app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query), context_getter=get_context), prefix="/graphql")


@app.get("/oauth/{service}/callback")  # plain HTTP route next to /graphql
def oauth_callback(service: str, code: str = "") -> str:
    return f"OAuth callback for {service} (code={code})"
