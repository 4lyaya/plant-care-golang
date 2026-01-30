package seeders

import (
	"log"
	"plant-care/internal/config"
	"plant-care/internal/models"

	"golang.org/x/crypto/bcrypt"
)

func SeedAdmin() {
	var count int64
	config.DB.Model(&models.User{}).Count(&count)

	if count > 0 {
		return // Sudah ada user, tidak perlu seed lagi
	}

	hash, _ := bcrypt.GenerateFromPassword([]byte("greenhouse2026"), bcrypt.DefaultCost)

	admin := models.User{
		Name:     "Head Gardener",
		Email:    "gardener@plantcare.com",
		Password: string(hash),
	}

	if err := config.DB.Create(&admin).Error; err != nil {
		log.Println("Gagal membuat user seeder:", err)
	} else {
		log.Println("User admin berhasil dibuat: gardener@plantcare.com")
	}
}
