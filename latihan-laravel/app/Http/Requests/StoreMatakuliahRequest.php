<?php
namespace App\Http\Requests;
use Illuminate\Foundation\Http\FormRequest;
class StoreMatakuliahRequest extends FormRequest
{
    public function authorize(): bool
    {
        return true;
    }
    public function rules(): array
    {
        return [
            'kode' => ['required', 'string', 'max:10', 'unique:matakuliahs,kode'],
            'nama' => ['required', 'string', 'max:100'],
            'sks' => ['required', 'integer', 'min:1', 'max:6'],
            'semester' => ['required', 'integer', 'min:1', 'max:8'],];
    }

    public function messages(): array
    {
        return [
            'kode.required' => 'Kode matakuliah wajib diisi',
            'kode.unique' => 'Kode matakuliah sudah terdaftar',
            'sks.min' => 'SKS minimal 1',
            'sks.max' => 'SKS maksimal 6',
        ];
    }
}