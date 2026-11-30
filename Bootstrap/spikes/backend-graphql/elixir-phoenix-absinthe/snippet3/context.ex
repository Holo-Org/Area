defmodule AreaWeb.Context do
  @moduledoc "Plug: reads the bearer token and puts the user into the Absinthe context. Stub: no verification."
  @behaviour Plug
  import Plug.Conn

  def init(opts), do: opts

  def call(conn, _opts) do
    context =
      case get_req_header(conn, "authorization") do
        ["Bearer " <> token] -> %{current_user: %{id: token}}
        _ -> %{}
      end

    Absinthe.Plug.put_options(conn, context: context)
  end
end
