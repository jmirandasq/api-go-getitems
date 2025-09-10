package entrypoints

import (
	"api-go-getitems/internal/domain"
	"errors"
	"log"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService domain.ProductService
}

func NewProductHandler(service domain.ProductService) *ProductHandler {
	return &ProductHandler{productService: service}
}

func (h *ProductHandler) handleError(c *gin.Context, err error) {
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		c.JSON(appErr.Code, gin.H{
			"error":   appErr.Type,
			"message": appErr.Message,
			"details": appErr.Details,
		})
		return
	}

	log.Printf("Unexpected error: %v", err)
	c.JSON(500, gin.H{
		"error":   "INTERNAL_SERVER_ERROR",
		"message": "An unexpected error occurred",
	})
}
func (h *ProductHandler) GetProductsByIDs(c *gin.Context) {
	var ids []string
	if err := c.ShouldBindJSON(&ids); err != nil {
		appErr := domain.ErrInvalidJSONFormat.WithDetails(err.Error())
		h.handleError(c, appErr)
		return
	}

	products, err := h.productService.GetProductsByIDs(ids)
	if err != nil {
		h.handleError(c, err)
		return
	}

	c.JSON(200, products)
}
