package repository

import (
	"errors"

	"gorm.io/gorm"
	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

var ErrBukanTerhapus = errors.New("data mahasiswa tidak dalam status terhapus")

type FilterMahasiswa struct {
	Cari       string
	Angkatan   int
	Halaman    int
	PerHalaman int
	Terhapus   bool
}

func Ambil(filter FilterMahasiswa) ([]model.Mahasiswa, int64, error) {
	if config.DB == nil {
		return nil, 0, errors.New("basis data belum terhubung")
	}

	var daftar []model.Mahasiswa
	var total int64

	kueri := config.DB.Model(&model.Mahasiswa{})
	if filter.Terhapus {
		kueri = kueri.Unscoped().Where("deleted_at IS NOT NULL")
	}

	if filter.Cari != "" {
		pola := "%" + filter.Cari + "%"
		kueri = kueri.Where("nama LIKE ? OR nim LIKE ?", pola, pola)
	}

	if filter.Angkatan > 0 {
		kueri = kueri.Where("angkatan = ?", filter.Angkatan)
	}

	err := kueri.Count(&total).Error
	if err != nil {
		return nil, 0, err
	}

	lompat := (filter.Halaman - 1) * filter.PerHalaman

	err = kueri.Preload("ProgramStudi").
		Order("nama ASC").
		Limit(filter.PerHalaman).
		Offset(lompat).
		Find(&daftar).Error
	if err != nil {
		return nil, 0, err
	}

	return daftar, total, nil
}

func AmbilPerId(id uint) (model.Mahasiswa, error) {
	if config.DB == nil {
		return model.Mahasiswa{}, errors.New("basis data belum terhubung")
	}

	var mahasiswa model.Mahasiswa

	err := config.DB.Preload("ProgramStudi").First(&mahasiswa, id).Error

	return mahasiswa, err
}

func Simpan(mahasiswa *model.Mahasiswa) error {
	if config.DB == nil {
		return errors.New("basis data belum terhubung")
	}
	return config.DB.Create(mahasiswa).Error
}

func Perbarui(mahasiswa *model.Mahasiswa) error {
	if config.DB == nil {
		return errors.New("basis data belum terhubung")
	}
	return config.DB.Save(mahasiswa).Error
}

func Hapus(mahasiswa *model.Mahasiswa) error {
	if config.DB == nil {
		return errors.New("basis data belum terhubung")
	}
	return config.DB.Delete(mahasiswa).Error
}

func Pulihkan(id uint) (model.Mahasiswa, error) {
	if config.DB == nil {
		return model.Mahasiswa{}, errors.New("basis data belum terhubung")
	}

	var mahasiswa model.Mahasiswa
	err := config.DB.Unscoped().Preload("ProgramStudi").First(&mahasiswa, id).Error
	if err != nil {
		return model.Mahasiswa{}, err
	}

	if !mahasiswa.DeletedAt.Valid {
		return mahasiswa, ErrBukanTerhapus
	}

	err = config.DB.Unscoped().Model(&model.Mahasiswa{}).Where("id = ?", id).Update("deleted_at", nil).Error
	if err != nil {
		return model.Mahasiswa{}, err
	}

	mahasiswa.DeletedAt = gorm.DeletedAt{}
	return mahasiswa, nil
}
