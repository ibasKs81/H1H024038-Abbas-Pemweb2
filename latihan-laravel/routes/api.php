<?php 

use App\Http\Controllers\Api\AuthController;
use App\Http\Controllers\Api\MahasiswaController; 
use App\Http\Controllers\Api\MatakuliahController;
use App\Http\Controllers\Api\ProgramStudiController;
use Illuminate\Support\Facades\Route; 

// --- RUTE PUBLIK (Tanpa Autentikasi) ---
Route::get('/status', function () { 
    return response()->json([ 
        'sukses' => true, 
        'pesan' => 'API Pemweb II aktif', 
        'waktu' => now()->toIso8601String(), 
    ]); 
});

// Autentikasi Publik dengan Throttle pada Login
Route::post('/auth/register', [AuthController::class, 'register']);
Route::post('/auth/login', [AuthController::class, 'login'])->middleware('throttle:5,1');

// Relasi Program Studi & Mahasiswa
Route::get('program-studi/{programStudi}/mahasiswa', [ProgramStudiController::class, 'mahasiswa']);

// --- RUTE TERPROTEKSI SANCTUM ---
Route::middleware('auth:sanctum')->group(function () {
    // Profil & Logout
    Route::get('/auth/profil', [AuthController::class, 'profil']);
    Route::put('/auth/password', [AuthController::class, 'updatePassword']);
    Route::post('/auth/logout', [AuthController::class, 'logout']);
    Route::post('/auth/logout-semua', [AuthController::class, 'logoutSemua']);
 
    // API Matakuliah
    Route::apiResource('matakuliah', MatakuliahController::class);

    // Read Operations (Akses Baca)
    Route::get('/mahasiswa', [MahasiswaController::class, 'index']);
    Route::get('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'show']);
 
    // Write Operations (Akses Tulis dengan Kemampuan Khusus)
    Route::middleware('ability:mahasiswa:tulis')->group(function () {
        Route::post('/mahasiswa', [MahasiswaController::class, 'store']);
        Route::put('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'update']);
        Route::patch('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'update']);
        Route::delete('/mahasiswa/{mahasiswa}', [MahasiswaController::class, 'destroy'])
                    ->middleware('peran.admin');    }); 
    
});
