package handlers

import (
	"encoding/csv"
	"fmt"
	"github.com/gin-gonic/gin"
	// "net/http"
	"plant-care/internal/config"
	"plant-care/internal/models"
)

func ExportPlantsCSV(c *gin.Context) {
	var plants []models.Plant
	config.DB.Find(&plants)

	// Set header supaya browser tahu ini file download-an
	c.Header("Content-Description", "File Transfer")
	c.Header("Content-Disposition", "attachment; filename=daftar_tanaman.csv")
	c.Header("Content-Type", "text/csv")

	writer := csv.NewWriter(c.Writer)
	defer writer.Flush()

	// Tulis Judul Kolom
	writer.Write([]string{"ID", "Nama Umum", "Spesies", "Status"})

	// Tulis Data Tanaman
	for _, p := range plants {
		row := []string{
			fmt.Sprintf("%d", p.ID),
			p.CommonName,
			p.Species,
			p.Status,
		}
		writer.Write(row)
	}
}
