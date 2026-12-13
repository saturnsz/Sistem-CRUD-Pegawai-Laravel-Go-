package controllers

import (
	"fmt"
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"
	"strconv"
	"strings"
	"time"

	"github.com/gin-gonic/gin"
	"gorm.io/gorm"
)

type CommentView struct {
	ID           uint
	UserName     string
	Inisial      string
	IsUserAdmin  bool
	UserTrack    string
	TierName     string
	TierClass    string
	Konten       string
	WaktuRelatif string
	CanDelete    bool
}

type PostView struct {
	ID            uint
	UserName      string
	Inisial       string
	IsUserAdmin   bool
	UserTrack     string
	TierName      string
	TierClass     string
	Kategori      string
	Konten        string
	LikesCount    int
	IsLiked       bool
	CommentsCount int
	Comments      []CommentView
	WaktuRelatif  string
	CanDelete     bool
}

func formatWaktuRelatif(t time.Time) string {
	durasi := time.Since(t)
	switch {
	case durasi < time.Minute:
		return "Baru saja"
	case durasi < time.Hour:
		return fmt.Sprintf("%d menit lalu", int(durasi.Minutes()))
	case durasi < 24*time.Hour:
		return fmt.Sprintf("%d jam lalu", int(durasi.Hours()))
	case durasi < 7*24*time.Hour:
		return fmt.Sprintf("%d hari lalu", int(durasi.Hours()/24))
	default:
		return t.Format("02 Jan 2006, 15:04")
	}
}

// GET /diskusi - Menampilkan linimasa postingan & komentar antar pegawai
func ShowDiskusiPage(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	if err := config.DB.First(&currentUser, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	isAdmin := currentUser.Role == "admin"
	filterKategori := strings.ToUpper(strings.TrimSpace(c.Query("kategori")))
	searchQuery := strings.TrimSpace(c.Query("q"))

	query := config.DB.
		Preload("User").
		Preload("Comments", func(db *gorm.DB) *gorm.DB {
			return db.Order("created_at asc")
		}).
		Preload("Comments.User").
		Order("created_at desc")

	if filterKategori != "" {
		query = query.Where("kategori = ?", filterKategori)
	}
	if searchQuery != "" {
		query = query.Where("konten LIKE ?", "%"+searchQuery+"%")
	}

	var rawPosts []models.DiskusiPost
	query.Find(&rawPosts)

	// Ambil daftar ID postingan yang sudah di-like oleh user yang sedang login
	var userLikes []models.DiskusiLike
	config.DB.Where("user_id = ?", currentUser.ID).Find(&userLikes)
	likedMap := make(map[uint]bool)
	for _, l := range userLikes {
		likedMap[l.PostID] = true
	}

	var postViews []PostView
	for _, p := range rawPosts {
		pTierName, pTierClass := getKaggleTier(p.User.TotalPoin)

		var commentViews []CommentView
		for _, cm := range p.Comments {
			cTierName, cTierClass := getKaggleTier(cm.User.TotalPoin)
			commentViews = append(commentViews, CommentView{
				ID:           cm.ID,
				UserName:     cm.User.Nama,
				Inisial:      getInitials(cm.User.Nama),
				IsUserAdmin:  cm.User.Role == "admin",
				UserTrack:    cm.User.Track,
				TierName:     cTierName,
				TierClass:    cTierClass,
				Konten:       cm.Konten,
				WaktuRelatif: formatWaktuRelatif(cm.CreatedAt),
				CanDelete:    cm.UserID == currentUser.ID || isAdmin,
			})
		}

		postViews = append(postViews, PostView{
			ID:            p.ID,
			UserName:      p.User.Nama,
			Inisial:       getInitials(p.User.Nama),
			IsUserAdmin:   p.User.Role == "admin",
			UserTrack:     p.User.Track,
			TierName:      pTierName,
			TierClass:     pTierClass,
			Kategori:      p.Kategori,
			Konten:        p.Konten,
			LikesCount:    p.LikesCount,
			IsLiked:       likedMap[p.ID],
			CommentsCount: len(commentViews),
			Comments:      commentViews,
			WaktuRelatif:  formatWaktuRelatif(p.CreatedAt),
			CanDelete:     p.UserID == currentUser.ID || isAdmin,
		})
	}

	var totalPosts int64
	var totalComments int64
	config.DB.Model(&models.DiskusiPost{}).Count(&totalPosts)
	config.DB.Model(&models.DiskusiComment{}).Count(&totalComments)

	c.HTML(http.StatusOK, "diskusi.html", gin.H{
		"activePage":     "diskusi",
		"userName":       currentUser.Nama,
		"userRole":       currentUser.Role,
		"userTrack":      currentUser.Track,
		"isAdmin":        isAdmin,
		"totalPoin":      currentUser.TotalPoin,
		"inisial":        getInitials(currentUser.Nama),
		"posts":          postViews,
		"filterKategori": filterKategori,
		"searchQuery":    searchQuery,
		"totalPosts":     totalPosts,
		"totalComments":  totalComments,
	})
}

// POST /diskusi - Membuat postingan diskusi baru
func CreateDiskusiPost(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	if err := config.DB.First(&currentUser, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	konten := strings.TrimSpace(c.PostForm("konten"))
	kategori := strings.ToUpper(strings.TrimSpace(c.PostForm("kategori")))

	validKategori := map[string]bool{
		"GENERAL": true, "FE": true, "BE": true, "ML": true, "DATA": true, "TANYA": true,
	}
	if !validKategori[kategori] {
		kategori = "GENERAL"
	}

	if konten != "" {
		if len([]rune(konten)) > 500 {
			konten = string([]rune(konten)[:500])
		}
		postBaru := models.DiskusiPost{
			UserID:   currentUser.ID,
			Kategori: kategori,
			Konten:   konten,
		}
		config.DB.Create(&postBaru)
	}

	c.Redirect(http.StatusFound, "/diskusi")
}

// POST /diskusi/:id/komentar - Menambahkan balasan komentar pada postingan
func CreateDiskusiComment(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	if err := config.DB.First(&currentUser, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	postID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/diskusi")
		return
	}

	var post models.DiskusiPost
	if err := config.DB.First(&post, postID).Error; err != nil {
		c.Redirect(http.StatusFound, "/diskusi")
		return
	}

	konten := strings.TrimSpace(c.PostForm("konten"))
	if konten != "" {
		komentarBaru := models.DiskusiComment{
			PostID: post.ID,
			UserID: currentUser.ID,
			Konten: konten,
		}
		config.DB.Create(&komentarBaru)
	}

	c.Redirect(http.StatusFound, fmt.Sprintf("/diskusi#post-%d", post.ID))
}

// POST /diskusi/:id/like - Toggle Like / Suka pada postingan (AJAX JSON)
func ToggleDiskusiLike(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	if err := config.DB.First(&currentUser, userID).Error; err != nil {
		c.JSON(http.StatusUnauthorized, gin.H{"error": "Unauthorized"})
		return
	}

	postID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "ID tidak valid"})
		return
	}

	var post models.DiskusiPost
	if err := config.DB.First(&post, postID).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "Postingan tidak ditemukan"})
		return
	}

	var existingLike models.DiskusiLike
	isLiked := false
	if err := config.DB.Where("post_id = ? AND user_id = ?", post.ID, currentUser.ID).First(&existingLike).Error; err == nil {
		// Sudah pernah like -> batal like
		config.DB.Delete(&existingLike)
		if post.LikesCount > 0 {
			post.LikesCount--
		}
		isLiked = false
	} else {
		// Belum like -> tambah like
		config.DB.Create(&models.DiskusiLike{
			PostID: post.ID,
			UserID: currentUser.ID,
		})
		post.LikesCount++
		isLiked = true
	}

	config.DB.Model(&post).Update("likes_count", post.LikesCount)

	c.JSON(http.StatusOK, gin.H{
		"liked":       isLiked,
		"likes_count": post.LikesCount,
	})
}

// POST /diskusi/:id/delete - Menghapus postingan (Pemilik Post atau Admin)
func DeleteDiskusiPost(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	config.DB.First(&currentUser, userID)

	var post models.DiskusiPost
	if err := config.DB.First(&post, c.Param("id")).Error; err == nil {
		if post.UserID == currentUser.ID || currentUser.Role == "admin" {
			config.DB.Where("post_id = ?", post.ID).Delete(&models.DiskusiComment{})
			config.DB.Where("post_id = ?", post.ID).Delete(&models.DiskusiLike{})
			config.DB.Delete(&post)
		}
	}

	c.Redirect(http.StatusFound, "/diskusi")
}

// POST /diskusi/komentar/:id/delete - Menghapus komentar (Pemilik Komentar atau Admin)
func DeleteDiskusiComment(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	config.DB.First(&currentUser, userID)

	var comment models.DiskusiComment
	if err := config.DB.First(&comment, c.Param("id")).Error; err == nil {
		postID := comment.PostID
		if comment.UserID == currentUser.ID || currentUser.Role == "admin" {
			config.DB.Delete(&comment)
		}
		c.Redirect(http.StatusFound, fmt.Sprintf("/diskusi#post-%d", postID))
		return
	}

	c.Redirect(http.StatusFound, "/diskusi")
}
