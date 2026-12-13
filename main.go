package main

import (
	"fmt"
	"os"
	"pegawai-go/config"
	"pegawai-go/routes"
)

func main() {
	config.ConnectDatabase()
	r := routes.SetupRouter()

	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	fmt.Println("Tampilan Web UI : http://localhost:" + port)
	fmt.Println("Endpoint API    : http://localhost:" + port + "/pegawai")
	r.Run(":" + port)
}