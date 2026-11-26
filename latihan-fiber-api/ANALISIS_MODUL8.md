# Analisis dan Pembahasan Praktikum Modul 8
**Mata Kuliah:** Pemrograman Web II  
**Program Studi:** Teknik Komputer, Fakultas Teknik, Universitas Jenderal Soedirman  
**Topik:** Validasi, JWT, dan Penanganan Galat Terstruktur pada Fiber  

---

## E. Tugas Praktikum

### 1. Endpoint `POST /api/auth/segarkan` (Refresh Token)
- Mengambil token yang masih berlaku dari header `Authorization: Bearer <token>`.
- Melakukan verifikasi keabsahan token dan memastikan token belum dicabut.
- Menerbitkan token baru dengan masa kedaluwarsa baru sesuai konfigurasi `JWT_TTL_MENIT`.

### 2. Aturan Validasi Kustom untuk NIM
- Diterapkan menggunakan `pemeriksa.RegisterValidation("nim", ...)` di `internal/validasi/validasi.go`.
- Menggunakan regex `^H[0-9]` untuk memastikan NIM diawali dengan huruf `H` diikuti oleh angka (contoh: `H1H024038` atau `H1A020001`).
- Ditambahkan ke tag validasi struct `PermintaanMahasiswa`: `validate:"required,min=5,max=20,nim"`.

### 3. Tabel Daftar Hitam Token (Token Blacklist) untuk Logout
- Dibuat model `DaftarHitamToken` di `internal/model/pengguna.go` dan dimigrasi secara otomatis melalui `config.Migrasi()`.
- Endpoint `POST /api/auth/logout` menyimpan token yang dicabut ke dalam database.
- Middleware `Autentikasi()` di `internal/middleware/autentikasi.go` memeriksa apakah token yang dikirimkan terdaftar pada tabel daftar hitam sebelum mengizinkan akses.

### 4. Perbandingan Implementasi Autentikasi: Modul 5 (Sanctum/Token Tersimpan) vs Modul 8 (JWT pada Fiber)

| Aspek | Modul 5 (Laravel Sanctum / State Token) | Modul 8 (JWT pada Fiber Go) |
|---|---|---|
| **Jumlah Kode & Kompleksitas** | Lebih ringkas di sisi pengguna karena Laravel menyediakan scaffolding bawaan (`HasApiTokens`), migrasi tabel `personal_access_tokens`, dan guard otomatis. | Membutuhkan penulisan kode manual yang lebih eksplisit di Go: utilitas penerbitan klaim, parser token HMAC, penanganan error, dan middleware kustom. |
| **Kemudahan Pemeliharaan** | Sangat mudah untuk mencabut/mengelola sesi (cukup menghapus baris di database), namun bergantung erat pada latensi database setiap kali permintaan datang. | Cepat dan *stateless*. Verifikasi token hanya memerlukan komputasi CPU lokal tanpa *query* database ke tabel user, sehingga performa jauh lebih tinggi pada traffic masif. |
| **Fleksibilitas & Skalabilitas** | Cocok untuk sistem monolitik atau arsitektur terpusat yang memerlukan fitur *force logout* instan secara mudah. | Sangat fleksibel untuk sistem terdistribusi/microservices, karena service lain cukup memegang `JWT_SECRET` yang sama untuk memvalidasi token tanpa perlu terkoneksi ke basis data autentikasi utama. |

---

## F. Pertanyaan Pembahasan

### 1. Mengapa bcrypt lebih sesuai untuk kata sandi dibandingkan fungsi hash cepat seperti SHA-256?
**Jawaban:**  
Fungsi hash cepat seperti SHA-256 dirancang untuk integritas data dan throughput tinggi, sehingga penyerang dengan perangkat keras modern (GPU/ASIC) dapat menguji miliaran tebakan per detik (*brute-force* atau *rainbow table*).  
Sebaliknya, **bcrypt** adalah algoritma *key derivation* adaptif yang sengaja dirancang lambat (*expensive computational cost*). Bcrypt memiliki parameter *cost factor* (work factor) yang dapat dinaikkan seiring perkembangan komputasi, serta secara otomatis menyertakan *salt* acak sehingga memperlambat serangan *brute force* secara signifikan.

### 2. Apa konsekuensi apabila nilai `JWT_SECRET` bocor?
**Jawaban:**  
Jika `JWT_SECRET` bocor:
1. **Pemalsuan Identitas (Impersonation):** Penyerang dapat membuat dan menandatangani token JWT sendiri dengan klaim apa pun, termasuk menyamar sebagai `admin` tanpa perlu mengetahui kata sandi asli.
2. **Bypass Autentikasi Total:** Server akan mempercayai token palsu tersebut sebagai token yang valid karena tanda tangan kriptografisnya (*signature*) cocok dengan secret yang ada di server.
3. **Penyusupan Data:** Penyerang dapat mengakses seluruh rute terlindungi dan memanipulasi data sistem.  
*Mitigasi:* Jika bocor, `JWT_SECRET` harus segera diganti di lingkungan produksi, yang konsekuensinya akan membatalkan semua token pengguna yang sedang aktif saat ini.

### 3. Mengapa penerapan logout pada JWT memerlukan usaha tambahan dibandingkan token tersimpan?
**Jawaban:**  
JWT bersifat **stateless**, artinya server tidak menyimpan status sesi di memori atau basis data; server hanya memverifikasi keabsahan tanda tangan token dan masa berlakunya (`exp`).  
Akibatnya, server tidak bisa langsung "menghapus" token dari dirinya sendiri. Agar logout dapat dilakukan sebelum waktu kedaluwarsa tiba, pengembang harus menambahkan mekanisme *stateful* buatan seperti:
- **Tabel Daftar Hitam (Token Blacklist):** Menyimpan token yang sudah logout hingga waktu kedaluwarsanya habis.
- **Penyimpanan Redis:** Menyimpan token yang dibatalkan dengan TTL otomatis.  
Hal ini menghilangkan sifat *purely stateless* dari JWT, sehingga memerlukan usaha implementasi tambahan.

### 4. Jelaskan alasan pesan login gagal sebaiknya tidak menyebutkan apakah email atau kata sandi yang salah.
**Jawaban:**  
Untuk mencegah kerentanan **User Enumeration** (pencacahan pengguna).  
Jika sistem merespons dengan *"Email tidak terdaftar"* atau *"Kata sandi salah"*, penyerang dapat mengetahui apakah suatu alamat email terdaftar di dalam sistem atau tidak. Penyerang kemudian dapat mengumpulkan daftar email valid pengguna dan memfokuskan serangan *credential stuffing* atau *brute force* ke akun-akun tersebut.  
Dengan menggunakan pesan umum seperti *"Email atau kata sandi tidak sesuai"*, penyerang tidak memperoleh informasi mengenai keberadaan akun di sistem.
