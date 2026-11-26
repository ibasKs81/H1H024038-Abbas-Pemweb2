package repository_test

import (
	"encoding/json"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/gofiber/fiber/v3"
	"gorm.io/gorm"
	"latihan-fiber-api/internal/auth"
	"latihan-fiber-api/internal/handler"
	"latihan-fiber-api/internal/middleware"
	"latihan-fiber-api/internal/model"
	"latihan-fiber-api/internal/router"
	"latihan-fiber-api/internal/validasi"
)

func TestProgramStudiSerialization(t *testing.T) {
	now := time.Now()
	item := model.ProgramStudiDenganJumlah{
		ProgramStudi: model.ProgramStudi{
			ID:        1,
			Kode:      "IF",
			Nama:      "Informatika",
			Jenjang:   "S1",
			CreatedAt: now,
			UpdatedAt: now,
		},
		JumlahMahasiswa: 25,
	}

	bytes, err := json.Marshal(item)
	if err != nil {
		t.Fatalf("Gagal marshal json: %v", err)
	}

	var parsed map[string]interface{}
	err = json.Unmarshal(bytes, &parsed)
	if err != nil {
		t.Fatalf("Gagal unmarshal json: %v", err)
	}

	if parsed["id"] != float64(1) {
		t.Errorf("expected id 1, got %v", parsed["id"])
	}
	if parsed["kode"] != "IF" {
		t.Errorf("expected kode 'IF', got %v", parsed["kode"])
	}
	if parsed["nama"] != "Informatika" {
		t.Errorf("expected nama 'Informatika', got %v", parsed["nama"])
	}
	if parsed["jenjang"] != "S1" {
		t.Errorf("expected jenjang 'S1', got %v", parsed["jenjang"])
	}
	if parsed["jumlah_mahasiswa"] != float64(25) {
		t.Errorf("expected jumlah_mahasiswa 25, got %v", parsed["jumlah_mahasiswa"])
	}
}

func TestProgramStudiRouting(t *testing.T) {
	app := fiber.New()
	router.Daftarkan(app)

	req := httptest.NewRequest("GET", "/api/program-studi", nil)
	resp, err := app.Test(req)
	if err != nil {
		t.Fatalf("Request /api/program-studi gagal: %v", err)
	}
	// Terlindungi middleware autentikasi, status adalah 401 Unauthorized, bukan 404
	if resp.StatusCode == 404 {
		t.Errorf("Route /api/program-studi tidak ditemukan (404)")
	}
}

func TestMahasiswaSoftDeleteSerialization(t *testing.T) {
	now := time.Now()
	mhs := model.Mahasiswa{
		ID:        1,
		Nim:       "H1H024038",
		Nama:      "Abbas",
		Email:     "abbas@example.com",
		Angkatan:  2024,
		Ipk:       3.85,
		Aktif:     true,
		CreatedAt: now,
		UpdatedAt: now,
		DeletedAt: gorm.DeletedAt{}, // belum terhapus
	}

	b, err := json.Marshal(mhs)
	if err != nil {
		t.Fatal(err)
	}

	var parsed map[string]interface{}
	if err := json.Unmarshal(b, &parsed); err != nil {
		t.Fatal(err)
	}

	if parsed["dihapus_pada"] != nil {
		t.Errorf("expected dihapus_pada to be nil, got %v", parsed["dihapus_pada"])
	}

	// Saat terhapus
	mhs.DeletedAt = gorm.DeletedAt{Time: now, Valid: true}
	bDeleted, err := json.Marshal(mhs)
	if err != nil {
		t.Fatal(err)
	}
	if err := json.Unmarshal(bDeleted, &parsed); err != nil {
		t.Fatal(err)
	}
	if parsed["dihapus_pada"] == nil {
		t.Errorf("expected dihapus_pada to be non-nil when deleted")
	}
}

func TestPulihkanMahasiswaRouting(t *testing.T) {
	app := fiber.New()
	router.Daftarkan(app)

	routes := []struct {
		method string
		path   string
	}{
		{"POST", "/api/mahasiswa/1/pulihkan"},
		{"PUT", "/api/mahasiswa/1/pulihkan"},
		{"POST", "/api/mahasiswa/pulihkan/1"},
		{"PUT", "/api/mahasiswa/pulihkan/1"},
		{"POST", "/api/mahasiswa/1/restore"},
		{"PUT", "/api/mahasiswa/1/restore"},
	}

	for _, r := range routes {
		req := httptest.NewRequest(r.method, r.path, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Request %s %s gagal: %v", r.method, r.path, err)
		}
		// Terlindungi middleware autentikasi, status bukan 404
		if resp.StatusCode == 404 {
			t.Errorf("Route %s %s tidak ditemukan (404)", r.method, r.path)
		}
	}
}

func TestJWTToken(t *testing.T) {
	secret := "secret-kunci-rahasia-uji"
	token, err := auth.TerbitkanToken(1, "admin", secret, 60)
	if err != nil {
		t.Fatalf("Gagal menerbitkan token: %v", err)
	}

	klaim, err := auth.PeriksaToken(token, secret)
	if err != nil {
		t.Fatalf("Gagal memeriksa token: %v", err)
	}

	if klaim.Subject != "1" {
		t.Errorf("Subject klaim salah: %s", klaim.Subject)
	}
	if klaim.Peran != "admin" {
		t.Errorf("Peran klaim salah: %s", klaim.Peran)
	}

	// Periksa jika rahasia salah
	_, errSalah := auth.PeriksaToken(token, "salah-secret")
	if errSalah == nil {
		t.Errorf("Token harusnya gagal jika secret tidak sesuai")
	}
}

func TestValidasi(t *testing.T) {
	// Data valid
	permintaanValid := handler.PermintaanMahasiswa{
		ProgramStudiID: 1,
		Nim:            "H1H024038",
		Nama:           "Abbas",
		Email:          "abbas@example.com",
		Angkatan:       2024,
		Ipk:            3.85,
	}
	if galat := validasi.Periksa(permintaanValid); len(galat) > 0 {
		t.Errorf("Data valid seharusnya tidak menghasilkan galat, tapi dapat: %v", galat)
	}

	// Data tidak valid: NIM tidak diawali H, email tidak valid, nama terlalu pendek
	permintaanInvalid := handler.PermintaanMahasiswa{
		ProgramStudiID: 0,
		Nim:            "A12345",
		Nama:           "Ab",
		Email:          "bukan-email",
		Angkatan:       1990,
		Ipk:            5.0,
	}
	galat := validasi.Periksa(permintaanInvalid)
	if len(galat) == 0 {
		t.Fatalf("Data invalid seharusnya menghasilkan galat")
	}

	adaGalatNim := false
	for _, g := range galat {
		if g.Field == "Nim" {
			adaGalatNim = true
		}
	}
	if !adaGalatNim {
		t.Errorf("Seharusnya ada galat pada field Nim karena tidak diawali 'H'")
	}
}

func TestHanyaPeranMiddleware(t *testing.T) {
	app := fiber.New()
	app.Get("/khusus-admin", func(c fiber.Ctx) error {
		c.Locals("peran", "mahasiswa")
		return c.Next()
	}, middleware.HanyaPeran("admin"), func(c fiber.Ctx) error {
		return c.SendString("ok")
	})

	req := httptest.NewRequest("GET", "/khusus-admin", nil)
	resp, _ := app.Test(req)
	if resp.StatusCode != 403 {
		t.Errorf("Peran mahasiswa harusnya 403 Forbidden pada endpoint admin, dapat: %d", resp.StatusCode)
	}
}

func TestAuthRoutes(t *testing.T) {
	app := fiber.New()
	router.Daftarkan(app)

	routes := []struct {
		method string
		path   string
	}{
		{"POST", "/api/auth/registrasi"},
		{"POST", "/api/auth/login"},
		{"GET", "/api/auth/profil"},
		{"POST", "/api/auth/segarkan"},
		{"POST", "/api/auth/logout"},
	}

	for _, r := range routes {
		req := httptest.NewRequest(r.method, r.path, nil)
		resp, err := app.Test(req)
		if err != nil {
			t.Fatalf("Request %s %s gagal: %v", r.method, r.path, err)
		}
		if resp.StatusCode == 404 {
			t.Errorf("Route %s %s tidak ditemukan (404)", r.method, r.path)
		}
	}
}
