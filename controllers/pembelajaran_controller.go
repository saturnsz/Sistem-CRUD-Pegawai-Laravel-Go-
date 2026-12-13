package controllers

import (
	"fmt"
	"net/http"
	"pegawai-go/config"
	"pegawai-go/models"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

type ModuleListItem struct {
	models.LearningModule
	IsCompleted bool
	IsActive    bool
}

// Mengubah URL YouTube biasa (watch?v=... atau youtu.be/...) menjadi URL embed iframe
func extractYoutubeEmbedURL(rawURL string) string {
	rawURL = strings.TrimSpace(rawURL)
	if rawURL == "" {
		return ""
	}
	if strings.Contains(rawURL, "youtube.com/embed/") {
		return rawURL
	}
	if strings.Contains(rawURL, "youtu.be/") {
		parts := strings.Split(rawURL, "youtu.be/")
		if len(parts) > 1 {
			videoID := strings.Split(parts[1], "?")[0]
			return "https://www.youtube.com/embed/" + videoID
		}
	}
	if strings.Contains(rawURL, "watch?v=") {
		parts := strings.Split(rawURL, "watch?v=")
		if len(parts) > 1 {
			videoID := strings.Split(parts[1], "&")[0]
			return "https://www.youtube.com/embed/" + videoID
		}
	}
	return rawURL
}

// GET /pembelajaran - Halaman Pembelajaran per Role (Tab Materi Baca & Tab Video)
func ShowPembelajaranPage(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	if err := config.DB.First(&currentUser, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	// 1. Tentukan Role Track yang dipilih (default mengikuti role user)
	selectedTrack := strings.ToUpper(strings.TrimSpace(c.Query("track")))
	if selectedTrack == "" {
		selectedTrack = currentUser.Track
	}
	validTracks := map[string]bool{"FE": true, "BE": true, "ML": true, "DATA": true}
	if !validTracks[selectedTrack] {
		selectedTrack = "FE"
	}

	// 2. Ambil seluruh modul untuk role tersebut
	var rawModules []models.LearningModule
	config.DB.Where("track = ?", selectedTrack).Order("urutan asc").Find(&rawModules)

	// 3. Ambil progres modul yang sudah diselesaikan user
	var progresses []models.LearningProgress
	config.DB.Where("user_id = ?", currentUser.ID).Find(&progresses)
	completedMap := make(map[uint]bool)
	for _, p := range progresses {
		completedMap[p.ModuleID] = true
	}

	// 4. Tentukan modul yang sedang dibuka (default modul pertama di track)
	selectedModuleID, _ := strconv.Atoi(c.Query("modul"))
	var activeModule models.LearningModule
	foundActive := false

	var moduleItems []ModuleListItem
	for idx, m := range rawModules {
		isActive := false
		if selectedModuleID > 0 && int(m.ID) == selectedModuleID {
			isActive = true
			activeModule = m
			foundActive = true
		} else if selectedModuleID == 0 && idx == 0 {
			isActive = true
			activeModule = m
			foundActive = true
		}

		moduleItems = append(moduleItems, ModuleListItem{
			LearningModule: m,
			IsCompleted:    completedMap[m.ID],
			IsActive:       isActive,
		})
	}

	if !foundActive && len(rawModules) > 0 {
		activeModule = rawModules[0]
		moduleItems[0].IsActive = true
	}

	// 5. Tentukan Tab aktif: "baca" (default) atau "video"
	activeTab := strings.ToLower(strings.TrimSpace(c.Query("tab")))
	if activeTab != "video" {
		activeTab = "baca"
	}

	// Pisahkan paragraf materi baca agar rapi dirender di HTML
	var paragrafList []string
	for _, p := range strings.Split(activeModule.MateriBaca, "\n\n") {
		if trimmed := strings.TrimSpace(p); trimmed != "" {
			paragrafList = append(paragrafList, trimmed)
		}
	}

	youtubeEmbedURL := extractYoutubeEmbedURL(activeModule.YoutubeURL)

	c.HTML(http.StatusOK, "pembelajaran.html", gin.H{
		"activePage":      "pembelajaran",
		"userName":        currentUser.Nama,
		"userRole":        currentUser.Role,
		"userTrack":       currentUser.Track,
		"isAdmin":         currentUser.Role == "admin",
		"totalPoin":       currentUser.TotalPoin,
		"selectedTrack":   selectedTrack,
		"trackFullName":   getTrackFullName(selectedTrack),
		"modules":         moduleItems,
		"activeModule":    activeModule,
		"isCompleted":     completedMap[activeModule.ID],
		"activeTab":       activeTab,
		"paragrafList":    paragrafList,
		"youtubeEmbedURL": youtubeEmbedURL,
		"justCompleted":   c.Query("completed") == "1",
		"videoUpdated":    c.Query("video_updated") == "1",
	})
}

// POST /pembelajaran/:id/selesai - Klaim selesai belajar & tambah +50 XP
func CompleteLearningModule(c *gin.Context) {
	userID := c.MustGet("user_id")
	var currentUser models.User
	if err := config.DB.First(&currentUser, userID).Error; err != nil {
		c.Redirect(http.StatusFound, "/login")
		return
	}

	moduleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/pembelajaran")
		return
	}

	var module models.LearningModule
	if err := config.DB.First(&module, moduleID).Error; err != nil {
		c.Redirect(http.StatusFound, "/pembelajaran")
		return
	}

	tab := c.DefaultPostForm("tab", "baca")

	// Cek apakah user sudah pernah menyelesaikan modul ini sebelumnya
	var existing models.LearningProgress
	if err := config.DB.Where("user_id = ? AND module_id = ?", currentUser.ID, module.ID).First(&existing).Error; err != nil {
		config.DB.Create(&models.LearningProgress{
			UserID:   currentUser.ID,
			ModuleID: module.ID,
		})
		if currentUser.Role != "admin" {
			currentUser.TotalPoin += 50
			config.DB.Save(&currentUser)
		}
		c.Redirect(http.StatusFound, fmt.Sprintf("/pembelajaran?track=%s&modul=%d&tab=%s&completed=1", module.Track, module.ID, tab))
		return
	}

	c.Redirect(http.StatusFound, fmt.Sprintf("/pembelajaran?track=%s&modul=%d&tab=%s", module.Track, module.ID, tab))
}

// POST /pembelajaran/:id/video - Khusus Admin: Menyimpan / memperbarui link YouTube nanti
func UpdateModuleVideoURL(c *gin.Context) {
	moduleID, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		c.Redirect(http.StatusFound, "/pembelajaran")
		return
	}

	var module models.LearningModule
	if err := config.DB.First(&module, moduleID).Error; err != nil {
		c.Redirect(http.StatusFound, "/pembelajaran")
		return
	}

	youtubeURL := strings.TrimSpace(c.PostForm("youtube_url"))
	config.DB.Model(&module).Update("youtube_url", youtubeURL)

	c.Redirect(http.StatusFound, fmt.Sprintf("/pembelajaran?track=%s&modul=%d&tab=video&video_updated=1", module.Track, module.ID))
}
