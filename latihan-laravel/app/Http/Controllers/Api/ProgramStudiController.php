<?php

namespace App\Http\Controllers\Api;

use App\Http\Controllers\Controller;
use App\Http\Resources\MahasiswaResource;
use App\Models\ProgramStudi;
use Illuminate\Http\Request;

class ProgramStudiController extends Controller
{
    /**
     * Endpoint GET /api/program-studi/{id}/mahasiswa
     */
    public function mahasiswa(Request $request, ProgramStudi $programStudi)
    {
        $perHalaman = min($request->integer('per_halaman', 10), 100);

        // Mengambil relasi mahasiswa milik prodi terkait dengan pagination
        $daftarMahasiswa = $programStudi->mahasiswa()->paginate($perHalaman);

        return MahasiswaResource::collection($daftarMahasiswa);
    }
}