package models

import "time"

type User struct {
	ID          uint         `gorm:"primaryKey" json:"id"`
	Nama        string       `gorm:"type:varchar(100);not null" json:"nama"`
	Email       string       `gorm:"type:varchar(100);uniqueIndex;not null" json:"email"`
	Password    string       `gorm:"type:varchar(255);not null" json:"-"`
	Role        string       `gorm:"type:varchar(20);default:'user';not null" json:"role"`
	Track       string       `gorm:"type:varchar(20);default:'FE';not null" json:"track"`
	Domisili    string       `gorm:"type:varchar(100);default:'Indonesia'" json:"domisili"`
	Bio         string       `gorm:"type:text" json:"bio"`
	GithubURL   string       `gorm:"type:varchar(255)" json:"github_url"`
	TotalPoin   int          `gorm:"default:0;not null" json:"total_poin"`
	QuizResults []QuizResult `gorm:"foreignKey:UserID" json:"quiz_results,omitempty"`
	CreatedAt   time.Time    `json:"created_at"`
	UpdatedAt   time.Time    `json:"updated_at"`
}
