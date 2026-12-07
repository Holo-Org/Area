package area;

import java.util.HashMap;
import java.util.Map;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.graphql.data.method.annotation.Argument;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.stereotype.Controller;

@SpringBootApplication
public class App {
  public static void main(String[] args) { SpringApplication.run(App.class, args); }
}

record Workflow(String id, String name) {}

// The expected, typed error the client must see.
class NotFoundException extends RuntimeException {
  NotFoundException() { super("workflow not found"); }
}

@Controller
class WorkflowController {
  private final Map<String, Workflow> workflows = new HashMap<>(); // empty: no database in this prototype

  @QueryMapping
  Workflow workflow(@Argument String id) {
    switch (id) {
      case "leak":
        // An ordinary error whose message holds the server's internals.
        throw new RuntimeException("pq: password authentication failed for user \"area_app\" (10.0.0.5:5432)");
      case "crash": {
        // An unexpected runtime fault: a NullPointerException (the map has no "crash").
        var w = workflows.get(id);
        return new Workflow(w.id(), w.name());
      }
      case "missing":
        throw new NotFoundException();
    }
    return new Workflow(id, "ok");
  }
}
