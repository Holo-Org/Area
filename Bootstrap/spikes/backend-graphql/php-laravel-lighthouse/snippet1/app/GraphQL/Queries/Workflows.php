<?php

namespace App\GraphQL\Queries;

// Found by convention: Query.workflows -> App\GraphQL\Queries\Workflows::__invoke
final class Workflows
{
    public function __invoke(): array
    {
        return [[
            'id' => '1', 'name' => 'Mail to Discord', 'enabled' => true,
            'nodes' => [['id' => 'n1', 'kind' => 'TRIGGER']],
        ]];
    }
}
