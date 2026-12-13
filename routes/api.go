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
	// 1. ROUTE PUBLIK (Tanpa Login)
	// ==========================================
	r.GET("/register", controllers.ShowRegisterPage)
	r.POST("/register", controllers.ProcessRegister)
	r.GET("/login", controllers.ShowLoginPage)
	r.POST("/login", controllers.ProcessLogin)
	r.GET("/logout", controllers.Logout)

	// ==========================================
	// 2. ROUTE TERPROTEKSI (Wajib Login: Admin & User)
	// ==========================================
	protected := r.Group("")
	protected.Use(middleware.AuthRequired())
	{
		protected.GET("/", controllers.ShowDashboardUI)

		// Endpoint Tambah Departemen (Khusus Admin)
		protected.POST("/departemen", middleware.AdminOnly(), controllers.CreateDepartemen)

		pegawaiGroup := protected.Group("/pegawai")
		{
			// Read-Only: Admin & User Biasa
			pegawaiGroup.GET("", controllers.GetAllPegawai)
			pegawaiGroup.GET("/:id", controllers.GetPegawaiByID)

			// Write: Khusus Admin
			adminOnly := pegawaiGroup.Group("")
			adminOnly.Use(middleware.AdminOnly())
			{
				adminOnly.POST("", controllers.CreatePegawai)
				adminOnly.PUT("/:id", controllers.UpdatePegawai)
				adminOnly.DELETE("/:id", controllers.DeletePegawai)
			}
		}
	}

	return r
}
