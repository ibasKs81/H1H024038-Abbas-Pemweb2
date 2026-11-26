package model

import "time"

type Matakuliah struct {
	ID       uint   `gorm:"primaryKey" json:"id"`
	Nama    string `gorm:"size:100" json:"nama"`
	Kode    string `gorm:"size:20;uniqueIndex" json:"kode"`
	SKS     int    `json:"sks"`
	DosenID uint   `gorm:"index" json:"dosen_id"`
	CreatedAt time.Time `json:"dibuat_pada"`
	UpdatedAt time.Time `json:"diubah_pada"`
}
func (Matakuliah) TableName() string {
	return "matakuliah"
}