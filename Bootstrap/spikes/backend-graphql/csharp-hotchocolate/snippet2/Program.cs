var builder = WebApplication.CreateBuilder(args);
builder.AddGraphQL().AddTypes();

var app = builder.Build();
app.MapGraphQL();
app.RunWithGraphQLCommands(args);

public enum NodeKind { Trigger, Reaction, Condition }

public record Node([property: ID] string Id, NodeKind Kind);

[UnionType("CreateWorkflowResult")]
public interface ICreateWorkflowResult;

public record Workflow([property: ID] string Id, string Name, bool Enabled, List<Node> Nodes) : ICreateWorkflowResult;
public record ValidationError(string Field, string Message) : ICreateWorkflowResult;

public record NodeInput(NodeKind Kind);
public record CreateWorkflowInput(string Name, List<NodeInput> Nodes);

public static class WorkflowStore { public static readonly List<Workflow> All = []; }

[QueryType]
public static partial class WorkflowQueries
{
    public static List<Workflow> GetWorkflows() => WorkflowStore.All;
}

[MutationType]
public static partial class WorkflowMutations
{
    // Domain rule (stub): a workflow needs a trigger node.
    private static ValidationError? Validate(CreateWorkflowInput input) =>
        input.Nodes.Any(n => n.Kind == NodeKind.Trigger) ? null : new("nodes", "A workflow needs a trigger node");

    public static ICreateWorkflowResult CreateWorkflow(CreateWorkflowInput input)
    {
        if (Validate(input) is { } error) return error;
        var wf = new Workflow((WorkflowStore.All.Count + 1).ToString(), input.Name, false,
            input.Nodes.Select((n, i) => new Node($"n{i + 1}", n.Kind)).ToList());
        WorkflowStore.All.Add(wf);
        return wf;
    }
}
