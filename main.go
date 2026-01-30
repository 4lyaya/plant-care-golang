package main

import (
	"log"
	"os"
	"plant-care/internal/config"
	"plant-care/internal/routes"
	"plant-care/internal/seeders"
	"plant-care/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/joho/godotenv"
)

// @title           PlantCare API
// @version         1.0
// @description     API sistem manajemen kebun digital untuk pemula pro.
// @host            localhost:8082
// @BasePath        /
// @securityDefinitions.apikey BearerAuth
// @in              header
// @name            Authorization

func main() {
	// 1. Load Environment
	if err := godotenv.Load(); err != nil {
		log.Println("Info: File .env tidak ditemukan, menggunakan env system")
	}

	// 2. Koneksi Database & Migrasi
	config.ConnectDB()
	config.Migrate()

	// 3. Jalankan Seeder (Buat akun admin otomatis)
	seeders.SeedAdmin()

	// 4. Setup Gin
	r := gin.Default()

	// 5. Setup Routes
	routes.SetupRouter(r)

	// 6. Jalankan Server
	port := os.Getenv("APP_PORT")
	if port == "" {
		port = "8080"
	}

	log.Printf("Kebun Digital PlantCare berjalan di port %s", port)
	r.Run(":" + port)

	// Jalankan pengecekan otomatis di background
	services.StartPlantChecker()

	// Upload Fotos
	r.Static("/uploads", "./uploads")
}
