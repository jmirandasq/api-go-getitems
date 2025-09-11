package usecase

import (
	"api-go-getitems/internal/domain"
	"api-go-getitems/internal/infrastructure/logger"
	"context"
	"errors"
	"strings"
)

type ProductUseCase struct {
	productRepo domain.ProductRepository
}

func NewProductUseCase(repo domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{productRepo: repo}
}
// GetProductsByIDs implementa la lógica de negocio para obtener productos
// Valida los IDs de entrada y delega la persistencia al repositorio
func (p *ProductUseCase) GetProductsByIDs(ids []string) ([]domain.Product, error) {
	ctx := context.Background()

	logger.Debug(ctx, "Starting product validation and retrieval",
		"ids_count", len(ids),
	)

	// Validar que se proporcionen IDs
	if len(ids) == 0 {
		logger.Warn(ctx, "Empty product IDs received")
		return nil, domain.ErrEmptyProductIDs
	}

	// Validar formato de cada ID
	for i, id := range ids {
		if strings.TrimSpace(id) == "" {
			logger.Warn(ctx, "Invalid product ID found",
				"position", i,
				"id", id,
			)
			return nil, domain.ErrInvalidProductID
		}
	}

	logger.Debug(ctx, "Product IDs validation passed",
		"valid_ids_count", len(ids),
	)

	// Delegar al repositorio para obtener datos
	products, err := p.productRepo.GetProductsByIDs(ids)
	if err != nil {
		var appErr *domain.AppError
		if errors.As(err, &appErr) {
			logger.Error(ctx, "Repository error occurred",
				"error_type", appErr.Type,
				"error_message", appErr.Message,
			)
			// Si es error de productos no encontrados, retornar los productos encontrados
			if appErr.Type == domain.ErrTypeProductNotFound {
				return products, appErr.WithContext("use_case:get_products_by_ids")
			}
			return nil, appErr.WithContext("use_case:get_products_by_ids")
		}
		logger.Error(ctx, "Unexpected repository error",
			"error", err.Error(),
		)
		return nil, err
	}

	logger.Info(ctx, "Products retrieved successfully from use case",
		"products_retrieved", len(products),
	)

	return products, nil
}
