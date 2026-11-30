<?php

namespace App\GraphQL\Queries;

use Nuwave\Lighthouse\Support\Contracts\GraphQLContext;

final class Me
{
    public function __invoke(mixed $root, array $args, GraphQLContext $context): ?string
    {
        return $context->user()?->getAuthIdentifier();
    }
}
