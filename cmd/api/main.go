package main

import (
	"api-go-getitems/internal/infrastructure/entrypoints"
	"api-go-getitems/internal/infrastructure/logger"
	"api-go-getitems/internal/infrastructure/persistence"
	"api-go-getitems/internal/usecase"
	"context"
	"os"

	"github.com/gin-gonic/gin"
)

func main() {
	// Configurar logging estructurado desde variables de entorno
	logLevel := os.Getenv("LOG_LEVEL")
	if logLevel == "" {
		logLevel = "INFO"
	}
	logger.Init(logLevel)

	ctx := context.Background()
	logger.Info(ctx, "Starting API server",
		"version", "1.0.0",
		"log_level", logLevel,
	)

	// Inyección de dependencias: Repository -> UseCase -> Handler
	repository := persistence.NewJSONStorage("internal/resources/products.json")
	useCase := usecase.NewProductUseCase(repository)
	router := gin.Default()

	// Health check para monitoreo
	router.GET("/health", func(c *gin.Context) {
		logger.Info(c.Request.Context(), "Health check requested")
		c.JSON(200, gin.H{"message": "API is running."})
	})

	// Endpoint principal: obtener productos por IDs para comparación
	router.POST("/productsByIDs", entrypoints.NewProductHandler(useCase).GetProductsByIDs)

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	logger.Info(ctx, "Server starting", "port", port)
	router.Run(":" + port)
}
