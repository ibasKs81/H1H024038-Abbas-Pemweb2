<?php

namespace App\Http\Middleware;

use Closure;
use Illuminate\Http\Request;
use Symfony\Component\HttpFoundation\Response;

class PeranAdmin
{
    /**
     * Handle an incoming request.
     */
    public function handle(Request $request, Closure $next): Response
    {
        // Cek apakah pengguna sudah terautentikasi dan memiliki peran 'admin'
        if ($request->user() && $request->user()->peran === 'admin') {
            return $next($request);
        }

        // Jika bukan admin, tolak dengan status 403 Forbidden
        return response()->json([
            'sukses' => false,
            'pesan' => 'Akses ditolak, tindakan ini hanya diizinkan untuk Admin',
        ], 403);
    }
}