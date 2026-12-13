package main

import (
	"os"
	"pegawai-go/config"
	"pegawai-go/routes"
)

func main() {
	config.ConnectDatabase()
	r := routes.SetupRouter()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}
	r.Run(":" + port)
}
