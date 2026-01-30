package config

import (
	"fmt"
	"os"
	"plant-care/internal/models"
	"log"
	"time"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

var DB *gorm.DB

func ConnectDB() {
	var err error
	dsn := fmt.Sprintf("%s:%s@tcp(%s:%s)/%s?parseTime=true",
		os.Getenv("DB_USER"),
		os.Getenv("DB_PASS"),
		os.Getenv("DB_HOST"),
		os.Getenv("DB_PORT"),
		os.Getenv("DB_NAME"),
	)

	// Coba koneksi berkali-kali (retry 10 kali)
	for i := 0; i < 10; i++ {
		DB, err = gorm.Open(mysql.Open(dsn), &gorm.Config{})
		if err == nil {
			log.Println("Berhasil terhubung ke database!")
			return
		}
		log.Printf("Gagal konek ke DB (percobaan %d), mencoba lagi dalam 2 detik...", i+1)
		time.Sleep(2 * time.Second)
	}

	panic("Gagal terhubung ke kebun database setelah beberapa kali mencoba!")
}

func Migrate() {
	DB.AutoMigrate(&models.User{}, &models.Plant{}, &models.WateringLog{})
}
