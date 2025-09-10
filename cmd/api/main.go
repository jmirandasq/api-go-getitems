package main

import (
	"api-go-getitems/internal/infrastructure/entrypoints"
	"api-go-getitems/internal/infrastructure/persistence"
	"api-go-getitems/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	repository := persistence.NewJSONStorage("internal/resources/products.json")
	useCase := usecase.NewProductUseCase(repository)
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API is running."})
	})

	router.GET("/products", entrypoints.NewProductHandler(useCase).GetProducts)
	router.POST("/productsByIDs", entrypoints.NewProductHandler(useCase).GetProductsByIDs)

	router.Run()
}
