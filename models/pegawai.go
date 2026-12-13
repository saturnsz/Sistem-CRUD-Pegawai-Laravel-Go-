package models

import "time"

type Pegawai struct {
	ID           uint        `gorm:"primaryKey" json:"id"`
	Nama         string      `gorm:"type:varchar(100);not null" json:"nama"`
	Jabatan      string      `gorm:"type:varchar(100);not null" json:"jabatan"`
	Gaji         int         `gorm:"not null" json:"gaji"`
	DepartemenID *uint       `json:"departemen_id"`
	Departemen   *Departemen `gorm:"foreignKey:DepartemenID" json:"departemen,omitempty"`
	CreatedAt    time.Time   `json:"created_at"`
	UpdatedAt    time.Time   `json:"updated_at"`
}

type PegawaiInput struct {
	Nama         string `json:"nama" binding:"required"`
	Jabatan      string `json:"jabatan" binding:"required"`
	Gaji         int    `json:"gaji" binding:"required"`
	DepartemenID uint   `json:"departemen_id" binding:"required"`
}
