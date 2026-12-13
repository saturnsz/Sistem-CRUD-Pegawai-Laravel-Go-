package controllers

import (
	"fmt"
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"
	"sort"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// GET /profil - Menampilkan halaman biodata lengkap user setelah registrasi
func ShowProfilePage(c *gin.Context) {
	userID := c.MustGet("user_id")
	var user models.User
	if err := config.DB.Preload("QuizResults").First(&user, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// Hitung statistik quiz user
	skorTertinggi := 0
	totalSkor := 0
	for _, qr := range user.QuizResults {
		if qr.Skor > skorTertinggi {
			skorTertinggi = qr.Skor
		}
		totalSkor += qr.Skor
	}
	rataRataSkor := 0
	if len(user.QuizResults) > 0 {
		rataRataSkor = totalSkor / len(user.QuizResults)
	}

	// Hitung peringkat global user di Leaderboard
	var allUsers []models.User
	config.DB.Where("role = ?", "user").Find(&allUsers)
	sort.Slice(allUsers, func(i, j int) bool {
		if allUsers[i].TotalPoin != allUsers[j].TotalPoin {
			return allUsers[i].TotalPoin > allUsers[j].TotalPoin
		}
		return allUsers[i].ID < allUsers[j].ID
	})

	peringkatGlobal := 0
	for idx, u := range allUsers {
		if u.ID == user.ID {
			peringkatGlobal = idx + 1
			break
		}
	}

	level, gelar := hitungLevelPlayer(user.TotalPoin)
	tierName, tierClass := getKaggleTier(user.TotalPoin)

	bioTampil := user.Bio
	if strings.TrimSpace(bioTampil) == "" {
		bioTampil = "Belum ada bio singkat. Lengkapi biodata Anda melalui form di bawah."
	}

	domisiliTampil := user.Domisili
	if strings.TrimSpace(domisiliTampil) == "" {
		domisiliTampil = "Indonesia"
	}

	c.HTML(http.StatusOK, "profile.html", gin.H{
		"activePage":      "profil",
		"user":            user,
		"userName":        user.Nama,
		"userRole":        user.Role,
		"userTrack":       user.Track,
		"isAdmin":         user.Role == "admin",
		"totalPoin":       user.TotalPoin,
		"inisial":         getInitials(user.Nama),
		"kodePegawai":     fmt.Sprintf("TC-%04d", user.ID),
		"trackFullName":   getTrackFullName(user.Track),
		"tanggalGabung":   user.CreatedAt.Format("02 January 2006, 15:04 WIB"),
		"domisiliTampil":  domisiliTampil,
		"bioTampil":       bioTampil,
		"level":           level,
		"gelar":           gelar,
		"tierName":        tierName,
		"tierClass":       tierClass,
		"peringkatGlobal": peringkatGlobal,
		"totalAnggota":    len(allUsers),
		"totalQuiz":       len(user.QuizResults),
		"skorTertinggi":   skorTertinggi,
		"rataRataSkor":    rataRataSkor,
		"updated":         c.Query("updated") == "1",
	})
}

// POST /profil/update - Memperbarui biodata user
func UpdateProfile(c *gin.Context) {
	userID := c.MustGet("user_id")
	var user models.User
	if err := config.DB.First(&user, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	nama := strings.TrimSpace(c.PostForm("nama"))
	domisili := strings.TrimSpace(c.PostForm("domisili"))
	bio := strings.TrimSpace(c.PostForm("bio"))
	githubURL := strings.TrimSpace(c.PostForm("github_url"))
	track := strings.ToUpper(strings.TrimSpace(c.PostForm("track")))

	if nama != "" {
		user.Nama = nama
	}
	user.Domisili = domisili
	user.Bio = bio
	user.GithubURL = githubURL

	if user.Role != "admin" {
		validTracks := map[string]bool{"FE": true, "BE": true, "ML": true, "DATA": true}
		if validTracks[track] {
			user.Track = track
		}
	}

	config.DB.Save(&user)

	// Perbarui data di session agar nama & track di sidebar langsung berubah
	session := sessions.Default(c)
	session.Set("user_name", user.Nama)
	session.Set("user_track", user.Track)
	session.Save()

	c.Redirect(http.StatusFound, "/profil?updated=1")
}
