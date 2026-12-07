import strawberry
from fastapi import FastAPI
from strawberry.extensions import MaskErrors
from strawberry.fastapi import GraphQLRouter

from schema import NotFoundError, Query

# original_error is None for parse and validation errors: the client keeps those.
masking = MaskErrors(should_mask_error=lambda e: e.original_error is not None and not isinstance(e.original_error, NotFoundError))
app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query, extensions=[masking])), prefix="/graphql")
