<?php

namespace App\GraphQL\Types;

// Union members: Lighthouse's default union type resolver uses class_basename($root),
// so these class names must match the GraphQL type names.
final class Workflow
{
    public function __construct(public string $id, public string $name, public bool $enabled, public array $nodes) {}
}

final class ValidationError
{
    public function __construct(public string $field, public string $message) {}
}
