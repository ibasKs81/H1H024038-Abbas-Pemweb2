package handler

import (
	"sort"
	"strconv"
	"strings"

	"github.com/gofiber/fiber/v3"
	"latihan-fiber-api/internal/model"
)

func DaftarMahasiswa(c fiber.Ctx) error {
	angkatan := c.Query("angkatan", "")
	urut := strings.ToLower(strings.TrimSpace(c.Query("urut", "")))

	// Salin data ke slice baru agar modifikasi/pengurutan tidak mengubah data sumber langsung
	hasil := make([]model.Mahasiswa, 0, len(model.Daftar))

	if angkatan == "" {
		hasil = append(hasil, model.Daftar...)
	} else {
		nilaiAngkatan, err := strconv.Atoi(angkatan)
		if err != nil {
			return fiber.NewError(fiber.StatusBadRequest, "Parameter angkatan harus berupa angka")
		}
		for i := 0; i < len(model.Daftar); i++ {
			if model.Daftar[i].Angkatan == nilaiAngkatan {
				hasil = append(hasil, model.Daftar[i])
			}
		}
	}

	// Tugas 2: Parameter kueri urut bernilai nama atau ipk
	if urut != "" {
		switch urut {
		case "nama":
			sort.Slice(hasil, func(i, j int) bool {
				return hasil[i].Nama < hasil[j].Nama
			})
		case "ipk":
			sort.Slice(hasil, func(i, j int) bool {
				return hasil[i].Ipk > hasil[j].Ipk // Diurutkan dari IPK tertinggi
			})
		default:
			return fiber.NewError(fiber.StatusBadRequest, "Parameter urut hanya boleh bernilai 'nama' atau 'ipk'")
		}
	}

	return c.JSON(fiber.Map{
		"sukses": true,
		"data":   hasil,
	})
}

func DetailMahasiswa(c fiber.Ctx) error {
	id, err := strconv.Atoi(c.Params("id"))
	if err != nil {
		return fiber.NewError(fiber.StatusBadRequest, "ID harus berupa angka")
	}

	for i := 0; i < len(model.Daftar); i++ {
		if model.Daftar[i].ID == id {
			return c.JSON(fiber.Map{
				"sukses": true,
				"data":   model.Daftar[i],
			})
		}
	}

	return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
}

// Tugas 1: Endpoint GET /api/mahasiswa/nim/:nim
func DetailMahasiswaByNim(c fiber.Ctx) error {
	nim := strings.TrimSpace(c.Params("nim"))

	for i := 0; i < len(model.Daftar); i++ {
		if strings.EqualFold(model.Daftar[i].Nim, nim) {
			return c.JSON(fiber.Map{
				"sukses": true,
				"data":   model.Daftar[i],
			})
		}
	}

	return fiber.NewError(fiber.StatusNotFound, "Mahasiswa tidak ditemukan")
}
