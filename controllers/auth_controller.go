package controllers

import (
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
	"golang.org/x/crypto/bcrypt"
)

// GET /register
func ShowRegisterPage(c *gin.Context) {
	session := sessions.Default(c)
	if session.Get("user_id") != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	c.HTML(http.StatusOK, "register.html", gin.H{
		"error": "",
	})
}

// POST /register
func ProcessRegister(c *gin.Context) {
	nama := strings.TrimSpace(c.PostForm("nama"))
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")
	confirmPassword := c.PostForm("confirm_password")

	if password != confirmPassword {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Konfirmasi password tidak cocok!",
			"nama":  nama,
			"email": email,
		})
		return
	}

	if len(password) < 6 {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Password minimal 6 karakter!",
			"nama":  nama,
			"email": email,
		})
		return
	}

	var existingUser models.User
	if err := config.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Email sudah terdaftar. Silakan gunakan email lain atau langsung login.",
			"nama":  nama,
			"email": email,
		})
		return
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Terjadi kesalahan saat mengenkripsi password.",
		})
		return
	}

	// Setiap user yang mendaftar mandiri otomatis mendapat role 'user'
	userBaru := models.User{
		Nama:     nama,
		Email:    email,
		Password: string(hashedPassword),
		Role:     "user",
	}

	if err := config.DB.Create(&userBaru).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Gagal menyimpan akun ke database.",
		})
		return
	}

	c.Redirect(http.StatusFound, "/login?registered=1")
}

// GET /login
func ShowLoginPage(c *gin.Context) {
	session := sessions.Default(c)
	if session.Get("user_id") != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	successMsg := ""
	if c.Query("registered") == "1" {
		successMsg = "Registrasi berhasil! Silakan login menggunakan akun baru Anda."
	}

	c.HTML(http.StatusOK, "login.html", gin.H{
		"error":   "",
		"success": successMsg,
	})
}

// POST /login
func ProcessLogin(c *gin.Context) {
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": "Email tidak terdaftar! Silakan registrasi terlebih dahulu.",
			"email": email,
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": "Password yang Anda masukkan salah!",
			"email": email,
		})
		return
	}

	// Simpan ID, Nama, dan Role user ke session
	session := sessions.Default(c)
	session.Set("user_id", user.ID)
	session.Set("user_name", user.Nama)
	session.Set("user_role", user.Role)
	session.Save()

	c.Redirect(http.StatusFound, "/")
}

// GET /logout
func Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()

	c.Redirect(http.StatusFound, "/login")
}