package entrypoints

import (
	"api-go-getitems/internal/domain"
	"log"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService domain.ProductService
}

func NewProductHandler(service domain.ProductService) *ProductHandler {
	return &ProductHandler{productService: service}
}
func (h *ProductHandler) GetProducts(c *gin.Context) {
	products, err := h.productService.GetProducts()
	if err != nil {
		log.Printf("Error getting products: %v", err)
		c.JSON(500, gin.H{"error": "Internal Server Error"})
		return
	}

	c.JSON(200, products)
}

func (h *ProductHandler) GetProductsByIDs(c *gin.Context) {
	var ids []string
	if err := c.ShouldBindJSON(&ids); err != nil {
		c.JSON(400, gin.H{"error": "Invalid JSON format"})
		return
	}

	products, err := h.productService.GetProductsByIDs(ids)
	if err != nil {
		log.Printf("Error getting products by IDs: %v", err)
		c.JSON(500, gin.H{"error": "Internal Server Error"})
		return
	}

	c.JSON(200, products)
}
