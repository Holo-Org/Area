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

  object :validation_error do
    field :field, non_null(:string)
    field :message, non_null(:string)
  end

  union :create_workflow_result do
    types [:workflow, :validation_error]
    resolve_type fn
      %{message: _}, _ -> :validation_error
      _, _ -> :workflow
    end
  end

  input_object :node_input do
    field :kind, non_null(:node_kind)
  end

  input_object :create_workflow_input do
    field :name, non_null(:string)
    field :nodes, non_null(list_of(non_null(:node_input)))
  end

  query do
    field :workflows, non_null(list_of(non_null(:workflow))), resolve: fn _, _, _ -> {:ok, []} end
  end

  mutation do
    field :create_workflow, non_null(:create_workflow_result) do
      arg :input, non_null(:create_workflow_input)
      resolve fn _, %{input: input}, _ -> {:ok, create_workflow(input)} end
    end
  end

  # Domain rule (stub): a workflow needs a trigger node.
  defp create_workflow(%{name: name, nodes: nodes}) do
    if Enum.any?(nodes, &(&1.kind == :trigger)) do
      nodes = nodes |> Enum.with_index(1) |> Enum.map(fn {n, i} -> %{id: "n#{i}", kind: n.kind} end)
      %{id: "1", name: name, enabled: false, nodes: nodes} # persistence omitted
    else
      %{field: "nodes", message: "A workflow needs a trigger node"}
    end
  end
end
