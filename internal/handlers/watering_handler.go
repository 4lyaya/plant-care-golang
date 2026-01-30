package handlers

import (
    "fmt"
    "net/http"
    "plant-care/internal/config"
    "plant-care/internal/models"

    "github.com/gin-gonic/gin"
)

func WaterPlant(c *gin.Context) {
    id := c.Param("id")
    var plant models.Plant

    // 1. Cari tanamannya di database
    if err := config.DB.First(&plant, id).Error; err != nil {
        c.JSON(http.StatusNotFound, gin.H{"error": "Tanaman tidak ditemukan"})
        return
    }

    // 2. Logika Tambah XP
    // Kita kasih bonus: kalau tanaman sedang 'butuh air', kasih XP lebih gede!
    xpGain := 20
    if plant.Status == "butuh air" {
        xpGain = 50 // Bonus karena rajin nyelametin tanaman
    }

    plant.XP += xpGain
    plant.Status = "sehat"

    // 3. Logika Level Up (Tiap 100 XP)
    if plant.XP >= 100 {
        plant.Level += 1
        plant.XP = plant.XP - 100 // Sisa XP nggak hangus, tapi masuk ke level berikutnya
        fmt.Printf("WIDIIH! %s naik ke Level %d!\n", plant.CommonName, plant.Level)
    }

    // 4. Update data ke database
    if err := config.DB.Save(&plant).Error; err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": "Gagal update data tanaman"})
        return
    }

    c.JSON(http.StatusOK, gin.H{
        "message": fmt.Sprintf("Tanaman %s berhasil disiram!", plant.CommonName),
        "data": gin.H{
            "level":  plant.Level,
            "xp":     plant.XP,
            "status": plant.Status,
            "gain":   xpGain,
        },
    })
}