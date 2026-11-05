@extends('layouts.app')
@section('judul', 'Detail Mahasiswa')

@section('konten')
<div class="mb-4">
    <a href="{{ route('mahasiswa.data') }}" class="btn btn-secondary btn-sm">&larr; Kembali</a>
</div>

<div class="card mb-4">
    <div class="card-header bg-primary text-white">
        <h5 class="card-title mb-0">Informasi Mahasiswa</h5>
    </div>
    <div class="card-body">
        <div class="row">
            <div class="col-md-6">
                <p><strong>NIM:</strong> {{ $mahasiswa->nim }}</p>
                <p><strong>Nama:</strong> {{ $mahasiswa->nama }}</p>
                <p><strong>Email:</strong> {{ $mahasiswa->email }}</p>
            </div>
            <div class="col-md-6">
                <p><strong>Program Studi:</strong> {{ $mahasiswa->programStudi->nama }} ({{ $mahasiswa->programStudi->jenjang }})</p>
                <p><strong>Angkatan:</strong> {{ $mahasiswa->angkatan }}</p>
                <p><strong>IPK:</strong> {{ $mahasiswa->ipk }}</p>
            </div>
        </div>
    </div>
</div>

<div class="card">
    <div class="card-header bg-dark text-white">
        <h5 class="card-title mb-0">Daftar Mata Kuliah yang Diambil</h5>
    </div>
    <div class="card-body">
        @if($mahasiswa->matakuliah->isEmpty())
            <p class="text-muted mb-0">Mahasiswa ini belum mengambil mata kuliah apa pun.</p>
        @else
            <table class="table table-bordered table-striped mb-0">
                <thead>
                    <tr>
                        <th>No</th>
                        <th>Kode</th>
                        <th>Mata Kuliah</th>
                        <th>SKS</th>
                        <th>Semester</th>
                        <th>Nilai</th>
                    </tr>
                </thead>
                <tbody>
                    @foreach ($mahasiswa->matakuliah as $index => $mk)
                    <tr>
                        <td>{{ $index + 1 }}</td>
                        <td>{{ $mk->kode }}</td>
                        <td>{{ $mk->nama }}</td>
                        <td>{{ $mk->sks }}</td>
                        <td>{{ $mk->semester }}</td>
                        <td>
                            <span class="badge bg-info text-dark">
                                {{ $mk->pivot->nilai ?? 'Belum ada nilai' }}
                            </span>
                        </td>
                    </tr>
                    @endforeach
                </tbody>
            </table>
        @endif
    </div>
</div>
@endsection