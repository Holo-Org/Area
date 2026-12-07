import strawberry
from fastapi import FastAPI
from strawberry.fastapi import GraphQLRouter

from schema import Query

app = FastAPI()
app.include_router(GraphQLRouter(strawberry.Schema(Query)), prefix="/graphql")
