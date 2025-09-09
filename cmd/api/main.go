package main

import (
	"api-go-getitems/cmd/handler"
	"api-go-getitems/internal/infrastructure/storage"
	"api-go-getitems/internal/usecase"

	"github.com/gin-gonic/gin"
)

func main() {
	repository := storage.NewJSONStorage("internal/infrastructure/storage/products.json")
	useCase := usecase.NewProductUseCase(repository)
	router := gin.Default()
	router.GET("/health", func(c *gin.Context) {
		c.JSON(200, gin.H{"message": "API is running."})
	})

	router.GET("/products", handler.NewProductHandler(useCase).GetProducts)

	router.Run()
}
