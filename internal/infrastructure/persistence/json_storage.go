package persistence

import (
	"api-go-getitems/internal/domain"
	"api-go-getitems/internal/infrastructure/logger"
	"context"
	"encoding/json"
	"os"
	"time"
)

type JSONStorage struct {
	FilePath string
}

func NewJSONStorage(filePath string) *JSONStorage {
	return &JSONStorage{FilePath: filePath}
}

// getProducts carga y parsea el archivo JSON de productos
// TODO: Implementar cache en memoria para evitar lecturas repetidas del archivo
func (s *JSONStorage) getProducts() (map[string]domain.Product, error) {
	ctx := context.Background()
	startTime := time.Now()

	logger.Debug(ctx, "Opening product file",
		"file_path", s.FilePath,
	)

	file, err := os.Open(s.FilePath)
	if err != nil {
		logger.Error(ctx, "Failed to open product file",
			"file_path", s.FilePath,
			"error", err.Error(),
		)
		return nil, domain.ErrProductFileNotFound
	}
	defer file.Close()

	var products map[string]domain.Product
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&products); err != nil {
		logger.Error(ctx, "Failed to decode JSON from product file",
			"file_path", s.FilePath,
			"error", err.Error(),
		)
		return nil, domain.ErrProductFileCorrupted
	}

	duration := time.Since(startTime)
	logger.Debug(ctx, "Products loaded successfully",
		"file_path", s.FilePath,
		"products_count", len(products),
		"duration_ms", duration.Milliseconds(),
	)

	return products, nil
}
// GetProductsByIDs implementa la interfaz ProductRepository
// Busca productos por sus IDs en el archivo JSON y retorna los encontrados
func (s *JSONStorage) GetProductsByIDs(ids []string) ([]domain.Product, error) {
	ctx := context.Background()

	logger.Debug(ctx, "Fetching products by IDs",
		"requested_ids_count", len(ids),
	)

	productsInFile, err := s.getProducts()
	if err != nil {
		return nil, err
	}

	// Preallocar slice con capacidad conocida para eficiencia
	var products = make([]domain.Product, 0, len(ids))
	var notFoundIDs []string

	// Buscar cada ID solicitado en el mapa de productos
	for _, id := range ids {
		value, exists := productsInFile[id]
		if exists {
			products = append(products, value)
		} else {
			notFoundIDs = append(notFoundIDs, id)
		}
	}

	// Retornar error si algunos productos no fueron encontrados
	// Pero incluir los productos que sí se encontraron
	if len(notFoundIDs) > 0 {
		logger.Warn(ctx, "Some products not found",
			"not_found_ids", notFoundIDs,
			"found_products_count", len(products),
		)
		return products, domain.NewMultipleProductsNotFoundError(notFoundIDs)
	}

	logger.Info(ctx, "All products found successfully",
		"products_count", len(products),
	)

	return products, nil
}
