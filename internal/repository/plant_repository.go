package repository

import (
	"plant-care/internal/config"
	"plant-care/internal/models"
)

type PlantRepository interface {
	GetAll() ([]models.Plant, error)
	// UPDATE DISINI: Tambahkan argumen string agar sesuai dengan implementasi
	GetAllWithLogs(search string, status string) ([]models.Plant, error)
	Add(plant *models.Plant) error
}

type plantRepo struct{}

func NewPlantRepository() PlantRepository { return &plantRepo{} }

func (r *plantRepo) GetAll() ([]models.Plant, error) {
	var plants []models.Plant
	err := config.DB.Find(&plants).Error
	return plants, err
}

// Ini sudah benar, tinggal nunggu restu dari interface di atas
func (r *plantRepo) GetAllWithLogs(search string, status string) ([]models.Plant, error) {
	var plants []models.Plant
	query := config.DB.Preload("WateringLogs")

	if search != "" {
		query = query.Where("common_name LIKE ?", "%"+search+"%")
	}

	if status != "" {
		query = query.Where("status = ?", status)
	}

	err := query.Find(&plants).Error
	return plants, err
}

func (r *plantRepo) Add(plant *models.Plant) error {
	return config.DB.Create(plant).Error
}
