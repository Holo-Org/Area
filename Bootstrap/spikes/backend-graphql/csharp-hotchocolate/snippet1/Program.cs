var builder = WebApplication.CreateBuilder(args);
builder.AddGraphQL().AddTypes(); // AddTypes is source-generated from [QueryType] etc.

var app = builder.Build();
app.MapGraphQL(); // POST /graphql; GET /graphql in a browser serves the Nitro IDE
app.RunWithGraphQLCommands(args); // also enables `dotnet run -- schema export`

public enum NodeKind { Trigger, Reaction, Condition } // -> TRIGGER, REACTION, CONDITION

public record Node([property: ID] string Id, NodeKind Kind);
public record Workflow([property: ID] string Id, string Name, bool Enabled, List<Node> Nodes);

[QueryType]
public static partial class WorkflowQueries
{
    public static List<Workflow> GetWorkflows() => // field "workflows" (Get prefix stripped)
        [new("1", "Mail to Discord", true, [new("n1", NodeKind.Trigger)])];
}
