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

	// Urutan penting: Migrasi Departemen dulu sebelum Pegawai
	database.AutoMigrate(&models.Departemen{}, &models.Pegawai{}, &models.User{})
	DB = database

	// 1. Seeder otomatis Departemen awal
	var deptCount int64
	DB.Model(&models.Departemen{}).Count(&deptCount)
	if deptCount == 0 {
		defaultDepts := []models.Departemen{
			{Nama: "IT"},
			{Nama: "HRD"},
			{Nama: "Finance"},
			{Nama: "Marketing"},
		}
		DB.Create(&defaultDepts)
		fmt.Println("Seeder: 4 Departemen awal berhasil dibuat (IT, HRD, Finance, Marketing)")
	}

	// Hubungkan data pegawai lama yang belum punya departemen ke departemen pertama (IT)
	var firstDept models.Departemen
	if err := DB.Order("id asc").First(&firstDept).Error; err == nil {
		DB.Model(&models.Pegawai{}).Where("departemen_id IS NULL").Update("departemen_id", firstDept.ID)
	}

	// 2. Seeder otomatis akun Admin
	var userCount int64
	DB.Model(&models.User{}).Count(&userCount)
	if userCount == 0 {
		hashedPassword, _ := bcrypt.GenerateFromPassword([]byte("password123"), bcrypt.DefaultCost)
		admin := models.User{
			Nama:     "Admin Perusahaan",
			Email:    "admin@gmail.com",
			Password: string(hashedPassword),
			Role:     "admin",
		}
		DB.Create(&admin)
		fmt.Println("Seeder: Akun default dibuat (admin@gmail.com / password123)")
	} else {
		DB.Model(&models.User{}).Where("email = ?", "admin@gmail.com").Update("role", "admin")
	}
}
