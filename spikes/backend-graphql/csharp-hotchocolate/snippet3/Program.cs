using System.Security.Claims;

var builder = WebApplication.CreateBuilder(args);
builder.AddGraphQL().AddTypes();

var app = builder.Build();

// Middleware: reads the bearer token and sets HttpContext.User.
// Stub: a real app uses AddAuthentication().AddJwtBearer(...) and verifies the token.
app.Use(async (ctx, next) =>
{
    var auth = ctx.Request.Headers.Authorization.ToString();
    if (auth.StartsWith("Bearer "))
        ctx.User = new ClaimsPrincipal(new ClaimsIdentity([new Claim("sub", auth["Bearer ".Length..])], "Bearer"));
    await next();
});

app.MapGraphQL();
// Plain HTTP route next to /graphql
app.MapGet("/oauth/{service}/callback", (string service, string? code) =>
    $"OAuth callback for {service} (code={code})");
app.RunWithGraphQLCommands(args);

[QueryType]
public static partial class MeQueries
{
    // Hot Chocolate injects the current ClaimsPrincipal into resolvers.
    public static string? GetMe(ClaimsPrincipal user) =>
        user.Identity?.IsAuthenticated == true ? user.FindFirstValue("sub") : null;
}
