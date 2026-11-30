package area;

import java.util.ArrayList;
import java.util.List;
import java.util.Optional;
import org.springframework.boot.SpringApplication;
import org.springframework.boot.autoconfigure.SpringBootApplication;
import org.springframework.graphql.data.method.annotation.Argument;
import org.springframework.graphql.data.method.annotation.MutationMapping;
import org.springframework.graphql.data.method.annotation.QueryMapping;
import org.springframework.stereotype.Controller;

@SpringBootApplication
public class App {
  public static void main(String[] args) { SpringApplication.run(App.class, args); }
}

enum NodeKind { TRIGGER, REACTION, CONDITION }
record Node(String id, NodeKind kind) {}
// Union members: the default type resolver maps the class simple name to the GraphQL type name.
record Workflow(String id, String name, boolean enabled, List<Node> nodes) {}
record ValidationError(String field, String message) {}
record NodeInput(NodeKind kind) {}
record CreateWorkflowInput(String name, List<NodeInput> nodes) {}

@Controller
class WorkflowController {
  private final List<Workflow> workflows = new ArrayList<>();

  // Domain rule (stub): a workflow needs a trigger node.
  static Optional<ValidationError> validate(CreateWorkflowInput in) {
    return in.nodes().stream().anyMatch(n -> n.kind() == NodeKind.TRIGGER)
        ? Optional.empty()
        : Optional.of(new ValidationError("nodes", "A workflow needs a trigger node"));
  }

  @QueryMapping
  List<Workflow> workflows() { return workflows; }

  @MutationMapping
  Object createWorkflow(@Argument CreateWorkflowInput input) { // Workflow | ValidationError
    var error = validate(input);
    if (error.isPresent()) return error.get();
    var nodes = new ArrayList<Node>();
    for (int i = 0; i < input.nodes().size(); i++) nodes.add(new Node("n" + (i + 1), input.nodes().get(i).kind()));
    var wf = new Workflow(String.valueOf(workflows.size() + 1), input.name(), false, nodes);
    workflows.add(wf);
    return wf;
  }
}
