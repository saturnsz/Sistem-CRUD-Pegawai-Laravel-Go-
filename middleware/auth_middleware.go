package middleware

import (
	"net/http"
	"strings"

	"github.com/gin-contrib/sessions"
	"github.com/gin-gonic/gin"
)

// AuthRequired memastikan pengguna sudah login
func AuthRequired() gin.HandlerFunc {
	return func(c *gin.Context) {
		session := sessions.Default(c)
		userID := session.Get("user_id")

		if userID == nil {
			if strings.HasPrefix(c.Request.URL.Path, "/pegawai") {
				c.JSON(http.StatusUnauthorized, gin.H{
					"error": "Akses ditolak. Silakan login terlebih dahulu.",
				})
				c.Abort()
				return
			}

			c.Redirect(http.StatusFound, "/login")
			c.Abort()
			return
		}

		role, ok := session.Get("user_role").(string)
		if !ok || role == "" {
			role = "user"
		}

		c.Set("user_id", userID)
		c.Set("user_name", session.Get("user_name"))
		c.Set("user_role", role)
		c.Next()
	}
}

// AdminOnly memastikan hanya pengguna dengan role 'admin' yang bisa melakukan perubahan data
func AdminOnly() gin.HandlerFunc {
	return func(c *gin.Context) {
		role := c.GetString("user_role")

		if role != "admin" {
			c.JSON(http.StatusForbidden, gin.H{
				"error": "Akses terlarang (403): Hanya Admin yang diizinkan menambah, mengubah, atau menghapus data.",
			})
			c.Abort()
			return
		}

		c.Next()
	}
}