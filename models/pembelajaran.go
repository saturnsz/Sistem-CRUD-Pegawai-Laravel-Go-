package models

import "time"

// LearningModule menyimpan materi baca & slot link video YouTube per Role Track
type LearningModule struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	Track       string    `gorm:"type:varchar(20);not null" json:"track"` // FE, BE, ML, DATA
	Urutan      int       `gorm:"not null" json:"urutan"`
	Judul       string    `gorm:"type:varchar(150);not null" json:"judul"`
	Ringkasan   string    `gorm:"type:varchar(255);not null" json:"ringkasan"`
	DurasiBaca  string    `gorm:"type:varchar(30);default:'5 Menit'" json:"durasi_baca"`
	DurasiVideo string    `gorm:"type:varchar(30);default:'10 Menit'" json:"durasi_video"`
	MateriBaca  string    `gorm:"type:text;not null" json:"materi_baca"`
	ContohKode  string    `gorm:"type:text" json:"contoh_kode"`
	YoutubeURL  string    `gorm:"type:varchar(255)" json:"youtube_url"` // Kosong dulu, link YT menyusul
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

// LearningProgress mencatat modul yang sudah diselesaikan user untuk klaim +50 XP
type LearningProgress struct {
	ID        uint `gorm:"primaryKey"`
	UserID    uint `gorm:"uniqueIndex:idx_user_module;not null"`
	ModuleID  uint `gorm:"uniqueIndex:idx_user_module;not null"`
	CreatedAt time.Time
}
