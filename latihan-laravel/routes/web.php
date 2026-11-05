<?php

use App\Http\Controllers\MahasiswaWebController; 
use App\Http\Controllers\MatakuliahController;
use Illuminate\Support\Facades\Route; 

Route::get('/', function () {
    return view('welcome');
});

Route::get('/salam', function () { 
    return 'Selamat datang di Pemrograman Web II'; 
}); 

Route::get('/semester/{angka}', function (int $angka) { 
    return 'Semester ke ' . $angka; 
})->whereNumber('angka'); 

// Rute Tampilan Web Mahasiswa
Route::get('/mahasiswa-data', [MahasiswaWebController::class, 'index'])->name('mahasiswa.data'); 
Route::get('/mahasiswa/{id}', [MahasiswaWebController::class, 'show'])->name('mahasiswa.show');

// Rute Tampilan Web Matakuliah
Route::get('/matakuliah', [MatakuliahController::class, 'index'])->name('matakuliah.index');
Route::get('/matakuliah/{kode}', [MatakuliahController::class, 'show'])->name('matakuliah.show');