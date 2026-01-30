package handlers

import (
	"github.com/gin-gonic/gin"
	"net/http"
	"plant-care/internal/services"
)

// AddPlant godoc
// @Summary      Tambah tanaman baru
// @Description  Menambahkan tanaman ke database kebun
// @Tags         garden
// @Accept       json
// @Produce      json
// @Param        plant  body      models.Plant  true  "Data Tanaman"
// @Success      201    {object}  models.Plant
// @Router       /garden/plants [post]
// @Security     BearerAuth

type PlantHandler struct {
	service services.PlantService
}

func NewPlantHandler(s services.PlantService) *PlantHandler {
	return &PlantHandler{service: s}
}

func (h *PlantHandler) GetPlants(c *gin.Context) {
	search := c.Query("search") // misal: ?search=monstera
	status := c.Query("status") // misal: ?status=sehat

	// Panggil service (pastikan service & interface juga diupdate argumennya)
	plants, err := h.service.ListPlants(search, status)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	c.JSON(http.StatusOK, plants)
}

func (h *PlantHandler) AddPlant(c *gin.Context) {
	var body struct {
		Name    string `json:"common_name" binding:"required"`
		Species string `json:"species" binding:"required"`
	}

	if err := c.ShouldBindJSON(&body); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// RegisterPlant tetap sama, tapi pastikan di model Plant,
	// field 'Status' sudah punya default value 'sehat'
	plant, err := h.service.RegisterPlant(body.Name, body.Species)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusCreated, plant)
}
