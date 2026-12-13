package routes

import (
	"os"
	"pegawai-go/controllers"
	"pegawai-go/middleware"

	"github.com/gin-contrib/sessions"
	"github.com/gin-contrib/sessions/cookie"
	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	secretKey := os.Getenv("APP_KEY")
	if secretKey == "" {
		secretKey = "kunci-rahasia-pegawai-go-2026"
	}
	store := cookie.NewStore([]byte(secretKey))
	r.Use(sessions.Sessions("pegawai_session", store))

	r.LoadHTMLGlob("templates/*")

	// ==========================================
	// 1. ROUTE PUBLIK
	// ==========================================
	r.GET("/register", controllers.ShowRegisterPage)
	r.POST("/register", controllers.ProcessRegister)
	r.GET("/login", controllers.ShowLoginPage)
	r.POST("/login", controllers.ProcessLogin)
	r.GET("/logout", controllers.Logout)

	// ==========================================
	// 2. ROUTE TERPROTEKSI (Wajib Login)
	// ==========================================
	protected := r.Group("")
	protected.Use(middleware.AuthRequired())
	{
		// Halaman 1 (User & Admin): Perkenalan Perusahaan
		protected.GET("/", controllers.ShowWelcomePage)

		// Halaman Leaderboard (User & Admin): Peringkat Poin Seluruh Anggota
		protected.GET("/leaderboard", controllers.ShowLeaderboardPage)

		// Halaman Profil & Biodata User
		protected.GET("/profil", controllers.ShowProfilePage)
		protected.POST("/profil/update", controllers.UpdateProfile)

		// Halaman Forum Diskusi Antar Pegawai (Twitter-style Feed)
		protected.GET("/diskusi", controllers.ShowDiskusiPage)
		protected.POST("/diskusi", controllers.CreateDiskusiPost)
		protected.POST("/diskusi/:id/komentar", controllers.CreateDiskusiComment)
		protected.POST("/diskusi/:id/like", controllers.ToggleDiskusiLike)
		protected.POST("/diskusi/:id/delete", controllers.DeleteDiskusiPost)
		protected.POST("/diskusi/komentar/:id/delete", controllers.DeleteDiskusiComment)

		// Halaman Pusat Pembelajaran (Pilih Role -> Materi Baca & Video)
		protected.GET("/pembelajaran", controllers.ShowPembelajaranPage)
		protected.POST("/pembelajaran/:id/selesai", controllers.CompleteLearningModule)
		protected.POST("/pembelajaran/:id/video", middleware.AdminOnly(), controllers.UpdateModuleVideoURL)
		
		// Halaman 2 (Khusus User): Pilih Role & Quiz Penilaian
		userOnly := protected.Group("")
		userOnly.Use(middleware.UserOnly())
		{
			userOnly.GET("/quiz", controllers.ShowQuizPage)
			userOnly.POST("/quiz/submit", controllers.SubmitQuiz)
		}

		// Halaman Khusus Admin: Lihat Nilai & Total Poin Quiz User + Kelola Pegawai
		adminOnlyPages := protected.Group("")
		adminOnlyPages.Use(middleware.AdminOnly())
		{
			adminOnlyPages.GET("/admin/nilai", controllers.ShowAdminScores)
			adminOnlyPages.GET("/pegawai-manager", controllers.ShowDashboardUI)
			adminOnlyPages.POST("/departemen", controllers.CreateDepartemen)
		}

		// REST API Pegawai & Export CSV
		pegawaiGroup := protected.Group("/pegawai")
		{
			pegawaiGroup.GET("", controllers.GetAllPegawai)
			pegawaiGroup.GET("/export/csv", controllers.ExportPegawaiCSV)
			pegawaiGroup.GET("/:id", controllers.GetPegawaiByID)

			adminAPI := pegawaiGroup.Group("")
			adminAPI.Use(middleware.AdminOnly())
			{
				adminAPI.POST("", controllers.CreatePegawai)
				adminAPI.PUT("/:id", controllers.UpdatePegawai)
				adminAPI.DELETE("/:id", controllers.DeletePegawai)
			}

		}
	}

	return r
}
