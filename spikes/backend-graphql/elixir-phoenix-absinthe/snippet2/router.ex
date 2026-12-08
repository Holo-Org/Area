defmodule AreaWeb.Router do
  use AreaWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
  end

  scope "/" do
    pipe_through :api
    forward "/graphql", Absinthe.Plug, schema: AreaWeb.Schema
  end

  forward "/graphiql", Absinthe.Plug.GraphiQL, schema: AreaWeb.Schema, interface: :simple
end
