defmodule AreaWeb.Schema do
  use Absinthe.Schema

  enum :node_kind do
    value :trigger
    value :reaction
    value :condition
  end

  object :node do
    field :id, non_null(:id)
    field :kind, non_null(:node_kind)
  end

  object :workflow do
    field :id, non_null(:id)
    field :name, non_null(:string)
    field :enabled, non_null(:boolean)
    field :nodes, non_null(list_of(non_null(:node)))
  end

  query do
    field :workflows, non_null(list_of(non_null(:workflow))) do
      resolve fn _, _, _ ->
        {:ok, [%{id: "1", name: "Mail to Discord", enabled: true, nodes: [%{id: "n1", kind: :trigger}]}]}
      end
    end
  end
end
