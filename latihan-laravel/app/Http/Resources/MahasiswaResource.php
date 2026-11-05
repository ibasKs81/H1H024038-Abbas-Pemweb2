<?php

namespace App\Http\Resources;

use Illuminate\Http\Request;
use Illuminate\Http\Resources\Json\JsonResource;

class MahasiswaResource extends JsonResource
{
    /**
     * Transform the resource into an array.
     *
     * @return array<string, mixed>
     */
    public function toArray(Request $request): array
    {
        // Daftar seluruh kolom default
        $data = [
            'id'               => $this->id,
            'program_studi_id' => $this->program_studi_id,
            'nim'              => $this->nim,
            'nama'             => $this->nama,
            'email'            => $this->email,
            'angkatan'         => $this->angkatan,
            'ipk'              => $this->ipk,
            'aktif'            => $this->aktif,
            'created_at'       => $this->created_at,
            'updated_at'       => $this->updated_at,
        ];

        // Jika klien mengirimkan parameter ?fields=... (contoh: ?fields=nim,nama,ipk)
        if ($request->filled('fields')) {
            // Ubah string "nim,nama,ipk" menjadi array ['nim', 'nama', 'ipk']
            $requestedFields = array_map('trim', explode(',', $request->query('fields')));

            // Filter array $data hanya untuk kunci/kolom yang diminta klien
            return array_intersect_key($data, array_flip($requestedFields));
        }

        return $data;
    }
}