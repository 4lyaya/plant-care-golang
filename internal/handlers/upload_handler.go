package handlers

import (
	"fmt"
	"net/http"
	"os" // Tambahkan import "os" untuk baca variabel sistem
	"path/filepath"
	"plant-care/internal/config"
	"plant-care/internal/models"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

func UploadPlantImage(c *gin.Context) {
	plantID := c.Param("id")
	file, err := c.FormFile("image")
	if err != nil {
		fmt.Printf("DEBUG ERROR: %v\n", err) // Cek terminal Docker kamu!
		c.JSON(http.StatusBadRequest, gin.H{
			"error":  "File tidak ditemukan atau format salah",
			"detail": err.Error(), // Kirim detail error ke Postman
		})
		return
	}

	extension := filepath.Ext(file.Filename)
	newFileName := uuid.New().String() + extension
	savePath := filepath.Join("uploads", newFileName)

	if err := c.SaveUploadedFile(file, savePath); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal simpan file"})
		return
	}

	// --- TARUH DI SINI BRO ---
	appURL := os.Getenv("APP_URL")
	if appURL == "" {
		appURL = "http://localhost:8082" // Default kalau di .env belum diset
	}
	imageURL := fmt.Sprintf("%s/uploads/%s", appURL, newFileName)
	// -------------------------

	// Update database dengan URL yang sudah dinamis
	config.DB.Model(&models.Plant{}).Where("id = ?", plantID).Update("image_url", imageURL)

	c.JSON(http.StatusOK, gin.H{
		"message": "Foto berhasil diupload!",
		"url":     imageURL,
	})
}
