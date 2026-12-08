<?php

namespace App\GraphQL\Mutations;

use App\GraphQL\Types\ValidationError;
use App\GraphQL\Types\Workflow;

final class CreateWorkflow
{
    // Domain rule (stub): a workflow needs a trigger node.
    private function validate(array $input): ?ValidationError
    {
        foreach ($input['nodes'] as $node) {
            if ($node['kind'] === 'TRIGGER') return null;
        }
        return new ValidationError('nodes', 'A workflow needs a trigger node');
    }

    public function __invoke(mixed $root, array $args): Workflow|ValidationError
    {
        $input = $args['input'];
        if ($error = $this->validate($input)) return $error;
        $nodes = array_map(fn ($n, $i) => ['id' => 'n'.($i + 1), 'kind' => $n['kind']], $input['nodes'], array_keys($input['nodes']));
        return new Workflow('1', $input['name'], false, $nodes); // persistence omitted
    }
}
