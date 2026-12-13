package models

import "time"

// SoalQuiz merepresentasikan satu pertanyaan pilihan ganda per role track
type SoalQuiz struct {
	ID         int
	Pertanyaan string
	OpsiA      string
	OpsiB      string
	OpsiC      string
	OpsiD      string
	Jawaban    string // "A", "B", "C", atau "D"
}

// QuizResult menyimpan riwayat dan skor hasil pengerjaan quiz user di database
type QuizResult struct {
	ID          uint      `gorm:"primaryKey" json:"id"`
	UserID      uint      `gorm:"not null" json:"user_id"`
	User        User      `gorm:"foreignKey:UserID" json:"user,omitempty"`
	Track       string    `gorm:"type:varchar(20);not null" json:"track"`
	Skor        int       `gorm:"not null" json:"skor"`
	PoinDidapat int       `gorm:"not null" json:"poin_didapat"`
	Benar       int       `gorm:"not null" json:"benar"`
	TotalSoal   int       `gorm:"not null" json:"total_soal"`
	Predikat    string    `gorm:"type:varchar(50);not null" json:"predikat"`
	CreatedAt   time.Time `json:"created_at"`
}
