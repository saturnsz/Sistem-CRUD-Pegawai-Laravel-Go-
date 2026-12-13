package models

import "time"

// Pegawai merepresentasikan tabel 'pegawais' di database XAMPP
type Pegawai struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"type:varchar(100);not null" json:"nama"`
	Jabatan   string    `gorm:"type:varchar(100);not null" json:"jabatan"`
	Gaji      int       `gorm:"not null" json:"gaji"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// PegawaiInput digunakan untuk validasi request POST dan PUT
type PegawaiInput struct {
	Nama    string `json:"nama" binding:"required"`
	Jabatan string `json:"jabatan" binding:"required"`
	Gaji    int    `json:"gaji" binding:"required"`
}