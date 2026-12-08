package area;

import java.util.List;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.stereotype.Controller;

@SpringBootApplication
public class App {
  public static void main(String[] args) { SpringApplication.run(App.class, args); }
}

enum NodeKind { TRIGGER, REACTION, CONDITION }
record Node(String id, NodeKind kind) {}
record Workflow(String id, String name, boolean enabled, List<Node> nodes) {}

@Controller
class WorkflowController {
  @QueryMapping // binds to Query.workflows in schema.graphqls
  List<Workflow> workflows() {
    return List.of(new Workflow("1", "Mail to Discord", true, List.of(new Node("n1", NodeKind.TRIGGER))));
  }
}
