defmodule AreaWeb.Schema do
  use Absinthe.Schema

  query do
    field :me, :string do
      resolve fn
        _, _, %{context: %{current_user: user}} -> {:ok, user.id}
        _, _, _ -> {:ok, nil}
      end
    end
  end
end
