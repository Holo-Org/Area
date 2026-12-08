defmodule AreaWeb.Router do
  use AreaWeb, :router

  pipeline :api do
    plug :accepts, ["json"]
  end

  pipeline :graphql do
    plug AreaWeb.Context
  end

  scope "/" do
    pipe_through [:api, :graphql]
    forward "/graphql", Absinthe.Plug, schema: AreaWeb.Schema
  end

  # Plain HTTP route next to /graphql
  scope "/", AreaWeb do
    get "/oauth/:service/callback", OAuthController, :callback
  end
end

defmodule AreaWeb.OAuthController do
  use AreaWeb, :controller

  def callback(conn, %{"service" => service} = params),
    do: text(conn, "OAuth callback for #{service} (code=#{params["code"]})")
end
