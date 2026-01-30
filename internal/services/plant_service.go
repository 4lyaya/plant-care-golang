package services

import (
	"plant-care/internal/models"
	"plant-care/internal/repository"
)

type PlantService interface {
	ListPlants(search string, status string) ([]models.Plant, error)
	RegisterPlant(name string, species string) (models.Plant, error)
}

type plantService struct {
	repo repository.PlantRepository
}

func NewPlantService(r repository.PlantRepository) PlantService {
	return &plantService{repo: r}
}

// UPDATE DISINI: Tambahkan (search string, status string)
func (s *plantService) ListPlants(search string, status string) ([]models.Plant, error) {
	// Pastikan memanggil GetAllWithLogs yang sudah kita buat di repo sebelumnya
	return s.repo.GetAllWithLogs(search, status)
}

func (s *plantService) RegisterPlant(name, species string) (models.Plant, error) {
	plant := models.Plant{CommonName: name, Species: species}
	err := s.repo.Add(&plant)
	return plant, err
}
