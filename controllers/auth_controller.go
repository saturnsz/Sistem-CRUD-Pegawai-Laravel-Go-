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

func ShowRegisterPage(c *gin.Context) {
	session := sessions.Default(c)
	if session.Get("user_id") != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}
	c.HTML(http.StatusOK, "register.html", gin.H{"error": "", "track": "FE"})
}

func ProcessRegister(c *gin.Context) {
	nama := strings.TrimSpace(c.PostForm("nama"))
	email := strings.TrimSpace(c.PostForm("email"))
	track := strings.ToUpper(strings.TrimSpace(c.PostForm("track")))
	domisili := strings.TrimSpace(c.PostForm("domisili"))
	bio := strings.TrimSpace(c.PostForm("bio"))
	password := c.PostForm("password")
	confirmPassword := c.PostForm("confirm_password")

	if domisili == "" {
		domisili = "Indonesia"
	}

	validTracks := map[string]bool{"FE": true, "BE": true, "ML": true, "DATA": true}
	if !validTracks[track] {
		track = "FE"
	}

	if password != confirmPassword {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Konfirmasi password tidak cocok!", "nama": nama, "email": email, "track": track, "domisili": domisili, "bio": bio,
		})
		return
	}

	if len(password) < 6 {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Password minimal 6 karakter!", "nama": nama, "email": email, "track": track, "domisili": domisili, "bio": bio,
		})
		return
	}

	var existingUser models.User
	if err := config.DB.Where("email = ?", email).First(&existingUser).Error; err == nil {
		c.HTML(http.StatusBadRequest, "register.html", gin.H{
			"error": "Email sudah terdaftar. Silakan gunakan email lain atau langsung login.",
			"nama":  nama, "email": email, "track": track, "domisili": domisili, "bio": bio,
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

	userBaru := models.User{
		Nama:      nama,
		Email:     email,
		Password:  string(hashedPassword),
		Role:      "user",
		Track:     track,
		Domisili:  domisili,
		Bio:       bio,
		TotalPoin: 0,
	}

	if err := config.DB.Create(&userBaru).Error; err != nil {
		c.HTML(http.StatusInternalServerError, "register.html", gin.H{
			"error": "Gagal menyimpan akun ke database.",
		})
		return
	}

	c.Redirect(http.StatusFound, "/login?registered=1")
}

func ShowLoginPage(c *gin.Context) {
	session := sessions.Default(c)
	if session.Get("user_id") != nil {
		c.Redirect(http.StatusFound, "/")
		return
	}

	successMsg := ""
	if c.Query("registered") == "1" {
		successMsg = "Registrasi berhasil! Silakan login untuk memulai onboarding perusahaan."
	}
	c.HTML(http.StatusOK, "login.html", gin.H{"error": "", "success": successMsg})
}

func ProcessLogin(c *gin.Context) {
	email := strings.TrimSpace(c.PostForm("email"))
	password := c.PostForm("password")

	var user models.User
	if err := config.DB.Where("email = ?", email).First(&user).Error; err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": "Email tidak terdaftar! Silakan registrasi terlebih dahulu.", "email": email,
		})
		return
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password)); err != nil {
		c.HTML(http.StatusUnauthorized, "login.html", gin.H{
			"error": "Password yang Anda masukkan salah!", "email": email,
		})
		return
	}

	session := sessions.Default(c)
	session.Set("user_id", user.ID)
	session.Set("user_name", user.Nama)
	session.Set("user_role", user.Role)
	session.Set("user_track", user.Track)
	session.Save()

	c.Redirect(http.StatusFound, "/")
}

func Logout(c *gin.Context) {
	session := sessions.Default(c)
	session.Clear()
	session.Save()
	c.Redirect(http.StatusFound, "/login")
}
