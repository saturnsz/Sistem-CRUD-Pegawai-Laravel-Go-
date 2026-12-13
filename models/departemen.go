package models

import "time"

type Departemen struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	Nama      string    `gorm:"type:varchar(100);uniqueIndex;not null" json:"nama"`
	Pegawais  []Pegawai `gorm:"foreignKey:DepartemenID" json:"pegawais,omitempty"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}
