<?php

namespace Database\Seeders;

use App\Models\Matakuliah;
use Illuminate\Database\Seeder;

class MatakuliahSeeder extends Seeder
{
    public function run(): void
    {
        $daftarMatakuliah = [
            ['kode' => 'TK101', 'nama' => 'Pemrograman Web II', 'sks' => 3, 'semester' => 4],
            ['kode' => 'TK102', 'nama' => 'Basis Data', 'sks' => 3, 'semester' => 3],
            ['kode' => 'TK103', 'nama' => 'Jaringan Komputer', 'sks' => 3, 'semester' => 4],
            ['kode' => 'TK104', 'nama' => 'Algoritma & Struktur Data', 'sks' => 4, 'semester' => 2],
        ];

        foreach ($daftarMatakuliah as $item) {
            Matakuliah::create($item);
        }
    }
}