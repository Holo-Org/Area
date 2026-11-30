<?php

use Illuminate\Support\Facades\Route;

// Plain HTTP route next to /graphql (Lighthouse registers /graphql itself)
Route::get('/oauth/{service}/callback', fn (string $service) =>
    "OAuth callback for {$service} (code=".request('code', '').')');
