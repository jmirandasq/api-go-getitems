package entrypoints

import (
	"api-go-getitems/internal/domain"
	"api-go-getitems/internal/infrastructure/logger"
	"errors"
	"fmt"
	"time"

	"github.com/gin-gonic/gin"
)

type ProductHandler struct {
	productService domain.ProductService
}

func NewProductHandler(service domain.ProductService) *ProductHandler {
	return &ProductHandler{productService: service}
}

// handleError centraliza el manejo de errores y logging estructurado
func (h *ProductHandler) handleError(c *gin.Context, err error) {
	ctx := c.Request.Context()

	// Verificar si es un error de aplicación customizado
	var appErr *domain.AppError
	if errors.As(err, &appErr) {
		logger.Error(ctx, "Application error occurred",
			"error_type", appErr.Type,
			"error_message", appErr.Message,
			"error_code", appErr.Code,
			"error_details", appErr.Details,
			"request_id", c.GetString("request_id"),
		)

		c.JSON(appErr.Code, gin.H{
			"error":   appErr.Type,
			"message": appErr.Message,
			"details": appErr.Details,
		})
		return
	}

	// Error inesperado del sistema
	logger.Error(ctx, "Unexpected error occurred",
		"error", err.Error(),
		"request_id", c.GetString("request_id"),
	)

	c.JSON(500, gin.H{
		"error":   "INTERNAL_SERVER_ERROR",
		"message": "An unexpected error occurred",
	})
}
// GetProductsByIDs maneja el endpoint principal para obtener productos por IDs
// Acepta un array JSON de IDs y retorna los detalles de productos para comparación
func (h *ProductHandler) GetProductsByIDs(c *gin.Context) {
	ctx := c.Request.Context()
	startTime := time.Now()

	// Generar ID único para tracing de request
	requestID := c.GetHeader("X-Request-ID")
	if requestID == "" {
		requestID = generateRequestID()
	}
	c.Set("request_id", requestID)

	logger.Info(ctx, "Processing product request",
		"request_id", requestID,
		"endpoint", "GetProductsByIDs",
	)

	// Validar formato JSON del request body
	var ids []string
	if err := c.ShouldBindJSON(&ids); err != nil {
		logger.Warn(ctx, "Invalid JSON format received",
			"request_id", requestID,
			"error", err.Error(),
		)

		appErr := domain.ErrInvalidJSONFormat.WithDetails(err.Error())
		h.handleError(c, appErr)
		return
	}

	logger.Debug(ctx, "Product IDs received",
		"request_id", requestID,
		"ids_count", len(ids),
		"ids", ids,
	)

	// Delegar lógica de negocio al caso de uso
	products, err := h.productService.GetProductsByIDs(ctx, ids)
	if err != nil {
		h.handleError(c, err)
		return
	}

	// Logging de métricas de performance
	duration := time.Since(startTime)
	logger.Info(ctx, "Request completed successfully",
		"request_id", requestID,
		"products_found", len(products),
		"duration_ms", duration.Milliseconds(),
	)

	c.JSON(200, products)
}

func generateRequestID() string {
	return fmt.Sprintf("req_%d", time.Now().UnixNano())
}
