package models

import "time"

// DiskusiPost merepresentasikan satu postingan (tweet) dari pegawai
type DiskusiPost struct {
	ID         uint             `gorm:"primaryKey" json:"id"`
	UserID     uint             `gorm:"not null" json:"user_id"`
	User       User             `gorm:"foreignKey:UserID" json:"user"`
	Kategori   string           `gorm:"type:varchar(30);default:'GENERAL';not null" json:"kategori"`
	Konten     string           `gorm:"type:text;not null" json:"konten"`
	LikesCount int              `gorm:"default:0;not null" json:"likes_count"`
	Comments   []DiskusiComment `gorm:"foreignKey:PostID;constraint:OnDelete:CASCADE" json:"comments"`
	CreatedAt  time.Time        `json:"created_at"`
	UpdatedAt  time.Time        `json:"updated_at"`
}

// DiskusiComment merepresentasikan balasan komentar pada sebuah postingan
type DiskusiComment struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PostID    uint      `gorm:"not null" json:"post_id"`
	UserID    uint      `gorm:"not null" json:"user_id"`
	User      User      `gorm:"foreignKey:UserID" json:"user"`
	Konten    string    `gorm:"type:text;not null" json:"konten"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

// DiskusiLike mencegah satu user melakukan spam like berkali-kali pada postingan yang sama
type DiskusiLike struct {
	ID        uint `gorm:"primaryKey"`
	PostID    uint `gorm:"uniqueIndex:idx_post_user;not null"`
	UserID    uint `gorm:"uniqueIndex:idx_post_user;not null"`
	CreatedAt time.Time
}
