package models

import (
	"gorm.io/gorm"
	"time"
)

type User struct {
	gorm.Model
	Name     string `json:"name"`
	Email    string `gorm:"unique" json:"email"`
	Password string `json:"-"`
}

type Plant struct {
	gorm.Model
	CommonName string `json:"common_name"`
	Species    string `json:"species"`
	Status     string `gorm:"default:'sehat'" json:"status"` // sehat, layu, butuh air
	ImageURL   string `json:"image_url"`

	// --- FITUR GAMIFICATION ---
	XP    int `gorm:"default:0" json:"xp"`    // Poin pengalaman
	Level int `gorm:"default:1" json:"level"` // Level tanaman

	WateringLogs []WateringLog `json:"watering_logs"` // Relasi One-to-Many
}

type WateringLog struct {
	ID        uint      `gorm:"primaryKey" json:"id"`
	PlantID   uint      `json:"plant_id"`
	WateredAt time.Time `json:"watered_at"`
	Note      string    `json:"note"`
}
