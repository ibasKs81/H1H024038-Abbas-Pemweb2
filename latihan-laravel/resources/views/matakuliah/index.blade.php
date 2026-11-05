@extends('layouts.app') 

@section('judul', 'Daftar Mata Kuliah') 

@section('konten') 
    <h1 class="h3 mb-4">Daftar Mata Kuliah</h1> 

    <x-kartu-info judul="Informasi"> 
        Data pada halaman ini masih berupa array statis. Pada modul berikutnya data akan diambil dari basis data. 
    </x-kartu-info> 

    <!-- Form Pencarian -->
    <form action="{{ route('matakuliah.index') }}" method="GET" class="mb-3">
        <div class="input-group">
            <input type="text" 
                   name="cari" 
                   class="form-control" 
                   placeholder="Cari berdasarkan kode atau nama mata kuliah..." 
                   value="{{ $cari ?? '' }}">
            <button class="btn btn-primary" type="submit">Cari</button>
            @if($cari)
                <a href="{{ route('matakuliah.index') }}" class="btn btn-outline-secondary">Reset</a>
            @endif
        </div>
    </form>

    <table class="table table-bordered bg-white"> 
        <thead> 
            <tr> 
                <th>Kode</th> 
                <th>Nama Mata Kuliah</th> 
                <th>SKS</th> 
                <th>Aksi</th> 
            </tr> 
        </thead> 
        <tbody> 
            @forelse ($daftarMatakuliah as $matakuliah) 
                <tr> 
                    <td>{{ $matakuliah['Kode'] }}</td> 
                    <td>{{ $matakuliah['nama'] }}</td> 
                    <td>
                        <!-- Komponen Badge SKS dipanggil di sini -->
                        <x-badge-sks :sks="$matakuliah['SKS']" />
                    </td> 
                    <td> 
                        <a href="{{ route('matakuliah.show', $matakuliah['Kode']) }}" class="btn btn-sm btn-primary"> 
                            Detail 
                        </a> 
                    </td> 
                </tr> 
            @empty 
                <tr> 
                    <td colspan="4" class="text-center text-muted">Mata kuliah tidak ditemukan</td> 
                </tr> 
            @endforelse 
        </tbody> 
    </table> 
@endsection