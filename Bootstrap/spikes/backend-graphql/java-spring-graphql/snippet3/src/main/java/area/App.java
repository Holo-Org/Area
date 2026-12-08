package area;

import java.util.Map;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.graphql.data.method.annotation.ContextValue;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.graphql.server.WebGraphQlInterceptor;
import org.springframework.graphql.server.WebGraphQlRequest;
import org.springframework.graphql.server.WebGraphQlResponse;
import org.springframework.stereotype.Component;
import org.springframework.stereotype.Controller;
import org.springframework.web.bind.annotation.GetMapping;
import org.springframework.web.bind.annotation.PathVariable;
import org.springframework.web.bind.annotation.RequestParam;
import org.springframework.web.bind.annotation.RestController;
import reactor.core.publisher.Mono;

@SpringBootApplication
public class App {
  public static void main(String[] args) { SpringApplication.run(App.class, args); }
}

record User(String id) {}

// "Middleware": reads the bearer token and puts the user into the GraphQL context.
// Stub: a real app would use Spring Security and verify the token.
@Component
class AuthInterceptor implements WebGraphQlInterceptor {
  @Override
  public Mono<WebGraphQlResponse> intercept(WebGraphQlRequest request, Chain chain) {
    String auth = request.getHeaders().getFirst("Authorization");
    if (auth != null && auth.startsWith("Bearer ")) {
      User user = new User(auth.substring("Bearer ".length()));
      request.configureExecutionInput((input, builder) -> builder.graphQLContext(Map.of("user", user)).build());
    }
    return chain.next(request);
  }
}

@Controller
class MeController {
  @QueryMapping
  String me(@ContextValue(required = false) User user) { return user == null ? null : user.id(); }
}

@RestController // plain HTTP route next to /graphql
class OAuthCallbackController {
  @GetMapping("/oauth/{service}/callback")
  String callback(@PathVariable String service, @RequestParam(defaultValue = "") String code) {
    return "OAuth callback for " + service + " (code=" + code + ")";
  }
}
