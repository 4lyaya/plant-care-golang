package routes

import (
	_ "plant-care/docs" // Pastikan ini sesuai dengan nama module di go.mod
	"plant-care/internal/handlers"
	"plant-care/internal/middleware"
	"plant-care/internal/repository"
	"plant-care/internal/services"

	"github.com/gin-gonic/gin"
	swaggerFiles "github.com/swaggo/files"
	ginSwagger "github.com/swaggo/gin-swagger"
)

func SetupRouter(r *gin.Engine) {
	// Inisialisasi Layer
	plantRepo := repository.NewPlantRepository()
	plantSvc := services.NewPlantService(plantRepo)
	plantHdl := handlers.NewPlantHandler(plantSvc)

	// Public Routes
	r.POST("/register", handlers.Register)
	r.POST("/login", handlers.Login)

	// SWAGGER ROUTE
	r.GET("/swagger/*any", ginSwagger.WrapHandler(swaggerFiles.Handler))

	// Protected Routes
	garden := r.Group("/garden")
	garden.Use(middleware.Auth())
	{
		garden.GET("/plants", plantHdl.GetPlants)
		garden.POST("/plants", plantHdl.AddPlant)
		garden.POST("/plants/:id/water", handlers.WaterPlant)
		garden.GET("/dashboard", handlers.GetDashboardSummary)
		// Tambahkan :id agar tahu foto tanaman mana yang diupload
		garden.POST("/plants/:id/upload", handlers.UploadPlantImage)
		garden.GET("/export/csv", handlers.ExportPlantsCSV)
	}
}
