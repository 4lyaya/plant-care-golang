package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"plant-care/internal/config"
	"plant-care/internal/models"
)

func GetDashboardSummary(c *gin.Context) {
	var totalPlants int64
	var healthyPlants int64
	var thirstyPlants int64

	// Hitung total semua tanaman
	config.DB.Model(&models.Plant{}).Count(&totalPlants)

	// Hitung yang sehat
	config.DB.Model(&models.Plant{}).Where("status = ?", "sehat").Count(&healthyPlants)

	// Hitung yang haus/butuh air
	config.DB.Model(&models.Plant{}).Where("status = ?", "Butuh Air").Count(&thirstyPlants)
	
	var recentLogs []models.WateringLog
	config.DB.Order("watered_at desc").Limit(5).Find(&recentLogs)

	c.JSON(http.StatusOK, gin.H{
		"total_tanaman":     totalPlants,
		"kondisi_sehat":     healthyPlants,
		"kondisi_haus":      thirstyPlants,
		"recent_activities": recentLogs, // Munculkan histori di sini
		"pesan_motivasi":    "Jangan lupa siram tanamanmu hari ini, Akmal!",
	})
}
