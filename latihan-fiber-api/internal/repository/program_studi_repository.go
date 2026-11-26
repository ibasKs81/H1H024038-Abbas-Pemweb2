package repository

import (
	"errors"

	"latihan-fiber-api/internal/config"
	"latihan-fiber-api/internal/model"
)

func AmbilProgramStudi(cari ...string) ([]model.ProgramStudiDenganJumlah, error) {
	if config.DB == nil {
		return nil, errors.New("basis data belum terhubung")
	}

	daftar := make([]model.ProgramStudiDenganJumlah, 0)

	kueri := config.DB.Model(&model.ProgramStudi{}).
		Select("program_studis.*, COUNT(mahasiswas.id) AS jumlah_mahasiswa").
		Joins("LEFT JOIN mahasiswas ON mahasiswas.program_studi_id = program_studis.id AND mahasiswas.deleted_at IS NULL")

	if len(cari) > 0 && cari[0] != "" {
		pola := "%" + cari[0] + "%"
		kueri = kueri.Where("program_studis.nama LIKE ? OR program_studis.kode LIKE ?", pola, pola)
	}

	err := kueri.Group("program_studis.id").
		Order("program_studis.id ASC").
		Scan(&daftar).Error

	return daftar, err
}

func AmbilProgramStudiPerId(id uint) (model.ProgramStudiDenganJumlah, error) {
	if config.DB == nil {
		return model.ProgramStudiDenganJumlah{}, errors.New("basis data belum terhubung")
	}

	var prodi model.ProgramStudiDenganJumlah

	err := config.DB.Model(&model.ProgramStudi{}).
		Select("program_studis.*, COUNT(mahasiswas.id) AS jumlah_mahasiswa").
		Joins("LEFT JOIN mahasiswas ON mahasiswas.program_studi_id = program_studis.id AND mahasiswas.deleted_at IS NULL").
		Where("program_studis.id = ?", id).
		Group("program_studis.id").
		Take(&prodi).Error

	return prodi, err
}
