package services

import (
	"log"
	"plant-care/internal/config"
	"plant-care/internal/models"
	"time"
)

func StartPlantChecker() {
	// Jalankan pengecekan setiap 1 jam
	go func() {
		for {
			log.Println("Sistem: Mengecek kondisi tanaman...")

			var plants []models.Plant
			// Ambil semua tanaman beserta log penyiraman terakhirnya
			config.DB.Preload("WateringLogs").Find(&plants)

			for _, plant := range plants {
				needsWater := false

				if len(plant.WateringLogs) == 0 {
					// Jika belum pernah disiram sama sekali sejak dibuat
					if time.Since(plant.CreatedAt).Hours() > 72 {
						needsWater = true
					}
				} else {
					// Ambil log terakhir
					lastLog := plant.WateringLogs[len(plant.WateringLogs)-1]
					if time.Since(lastLog.WateredAt).Hours() > 72 {
						needsWater = true
					}
				}

				if needsWater {
					config.DB.Model(&plant).Update("status", "Butuh Air")
					log.Printf("Tanaman [%s] kehausan! Status diupdate.", plant.CommonName)
				}
			}

			time.Sleep(1 * time.Hour) // Tunggu 1 jam sebelum cek lagi
		}
	}()
}
