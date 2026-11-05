<?php
namespace App\Http\Controllers;

use Illuminate\Http\Request;

class MatakuliahController extends Controller
{
    private $daftarMatakuliah = [
        ['Kode' => 'TK02401', 'nama' => 'IoT', 'SKS' => 3],
        ['Kode' => 'TK02402', 'nama' => 'Sistem Komputer', 'SKS' => 3],
        ['Kode' => 'TK02403', 'nama' => 'Pengolahan Citra', 'SKS' => 3],
        ['Kode' => 'TK02404', 'nama' => 'Pemrograman Web II', 'SKS' => 3],
        ['Kode' => 'TK02405', 'nama' => 'Jaringan Komputer', 'SKS' => 2],
    ];

    public function index(Request $request)
    {
        // 1. Ambil kata kunci dari query string (?cari=...)
        $cari = $request->query('cari');

        $dataFiltered = collect($this->daftarMatakuliah);

        // 2. Jika ada query pencarian, filter array berdasarkan nama atau Kode
        if ($cari) {
            $dataFiltered = $dataFiltered->filter(function ($item) use ($cari) {
                return stripos($item['nama'], $cari) !== false || stripos($item['Kode'], $cari) !== false;
            });
        }

        // 3. Kirim data yang sudah difilter dan kata kunci ke view
        return view('matakuliah.index', [
            'daftarMatakuliah' => $dataFiltered,
            'cari' => $cari
        ]);
    }

    public function show($kode)
    {
        $matakuliah = collect($this->daftarMatakuliah)->firstWhere('Kode', $kode);

        if (!$matakuliah) {
            abort(404);
        }

        return view('matakuliah.show', compact('matakuliah'));
    }
}