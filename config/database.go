package config

import (
	"fmt"
	"os"
	"pegawai-go/models"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"
	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDatabase() {
	err := godotenv.Load()
	if err != nil {
		fmt.Println("Peringatan: File .env tidak ditemukan, menggunakan environment sistem.")
	}

	dbUser := os.Getenv("DB_USER")
	dbPass := os.Getenv("DB_PASS")
	dbHost := os.Getenv("DB_HOST")
	dbPort := os.Getenv("DB_PORT")
	dbName := os.Getenv("DB_NAME")

	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?charset=utf8mb4&parseTime=True&loc=Local",
		dbUser, dbPass, dbHost, dbPort, dbName,
	)

	database, err := gorm.Open(mysql.Open(dsn), &gorm.Config{})
	if err != nil {
		panic("Gagal terhubung ke database XAMPP: " + err.Error())
	}

	// Buat/update tabel 'pegawais' dan 'users' secara otomatis
	database.AutoMigrate(&models.Pegawai{}, &models.User{})
	DB = database

	// Seeder otomatis akun Admin pertama jika tabel users masih kosong
	var count int64
	DB.Model(&models.User{}).Count(&count)
	if count == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		admin := models.User{
			Nama:     "Admin Perusahaan",
			Email:    "admin@gmail.com",
			Password: string(hashedPassword),
		}
		DB.Create(&admin)
		fmt.Println("Seeder: Akun default dibuat (admin@gmail.com / password123)")
	}
}