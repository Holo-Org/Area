<?php

namespace App\Providers;

use Illuminate\Auth\GenericUser;
use Illuminate\Http\Request;
use Illuminate\Support\Facades\Auth;
use Illuminate\Support\ServiceProvider;

class AppServiceProvider extends ServiceProvider
{
    public function boot(): void
    {
        // "Middleware": a closure request guard reads the bearer token.
        // Stub: a real app verifies the token (Sanctum / JWT / session).
        Auth::viaRequest('bearer-stub', fn (Request $request) =>
            ($token = $request->bearerToken()) ? new GenericUser(['id' => $token]) : null);
    }
}
