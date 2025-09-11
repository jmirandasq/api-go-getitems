package usecase

import (
	"api-go-getitems/internal/domain"
	"api-go-getitems/internal/infrastructure/logger"
	"context"
	"errors"
	"testing"
)

func init() {
	// Inicializar logger para tests - solo errores críticos
	logger.Init("ERROR")
}

// MockProductRepository simula el repositorio para tests
type MockProductRepository struct {
	products    map[string]domain.Product
	shouldError bool
	errorToReturn error
}

func (m *MockProductRepository) GetProductsByIDs(ctx context.Context, ids []string) ([]domain.Product, error) {
	if m.shouldError {
		return nil, m.errorToReturn
	}

	var products []domain.Product
	var notFoundIDs []string

	for _, id := range ids {
		if product, exists := m.products[id]; exists {
			products = append(products, product)
		} else {
			notFoundIDs = append(notFoundIDs, id)
		}
	}

	if len(notFoundIDs) > 0 {
		// Retornar productos encontrados junto con el error
		return products, domain.NewMultipleProductsNotFoundError(notFoundIDs)
	}

	return products, nil
}

func createMockProducts() map[string]domain.Product {
	return map[string]domain.Product{
		"1": {
			ID:          "1",
			Name:        "Producto Test 1",
			ImageURL:    "http://test.com/1.jpg",
			Description: "Descripción test 1",
			Price:       100.0,
			Rating:      4.5,
			Specifications: domain.Specifications{
				Color:      "Rojo",
				Weight:     1.0,
				WeightUnit: "kg",
			},
		},
		"2": {
			ID:          "2",
			Name:        "Producto Test 2",
			ImageURL:    "http://test.com/2.jpg",
			Description: "Descripción test 2",
			Price:       200.0,
			Rating:      3.8,
			Specifications: domain.Specifications{
				Color:      "Azul",
				Weight:     2.0,
				WeightUnit: "kg",
			},
		},
	}
}

func TestProductUseCase_GetProductsByIDs_Success(t *testing.T) {
	// Arrange
	mockRepo := &MockProductRepository{
		products: createMockProducts(),
	}
	useCase := NewProductUseCase(mockRepo)

	// Act
	ctx := context.Background()
	products, err := useCase.GetProductsByIDs(ctx, []string{"1", "2"})

	// Assert
	if err != nil {
		t.Errorf("Expected no error, got %v", err)
	}

	if len(products) != 2 {
		t.Errorf("Expected 2 products, got %d", len(products))
	}

	if products[0].ID != "1" || products[1].ID != "2" {
		t.Errorf("Products not returned in expected order")
	}
}

func TestProductUseCase_GetProductsByIDs_EmptyIDs(t *testing.T) {
	// Arrange
	mockRepo := &MockProductRepository{
		products: createMockProducts(),
	}
	useCase := NewProductUseCase(mockRepo)

	// Act
	ctx := context.Background()
	products, err := useCase.GetProductsByIDs(ctx, []string{})

	// Assert
	if err == nil {
		t.Error("Expected error for empty IDs, got nil")
	}

	var appErr *domain.AppError
	if !errors.As(err, &appErr) {
		t.Error("Expected AppError type")
	}

	if appErr.Type != domain.ErrTypeEmptyRequest {
		t.Errorf("Expected ErrTypeEmptyRequest, got %s", appErr.Type)
	}

	if products != nil {
		t.Error("Expected nil products for empty IDs")
	}
}

func TestProductUseCase_GetProductsByIDs_InvalidID(t *testing.T) {
	// Arrange
	mockRepo := &MockProductRepository{
		products: createMockProducts(),
	}
	useCase := NewProductUseCase(mockRepo)

	// Act
	ctx := context.Background()
	products, err := useCase.GetProductsByIDs(ctx, []string{"1", "", "2"})

	// Assert
	if err == nil {
		t.Error("Expected error for invalid ID, got nil")
	}

	var appErr *domain.AppError
	if !errors.As(err, &appErr) {
		t.Error("Expected AppError type")
	}

	if appErr.Type != domain.ErrTypeInvalidProductID {
		t.Errorf("Expected ErrTypeInvalidProductID, got %s", appErr.Type)
	}

	if products != nil {
		t.Error("Expected nil products for invalid ID")
	}
}

func TestProductUseCase_GetProductsByIDs_ProductNotFound(t *testing.T) {
	// Arrange
	mockRepo := &MockProductRepository{
		products: createMockProducts(),
	}
	useCase := NewProductUseCase(mockRepo)

	// Act
	ctx := context.Background()
	products, err := useCase.GetProductsByIDs(ctx, []string{"1", "999", "2"})

	// Assert
	if err == nil {
		t.Error("Expected error for not found product, got nil")
	}

	var appErr *domain.AppError
	if !errors.As(err, &appErr) {
		t.Error("Expected AppError type")
	}

	if appErr.Type != domain.ErrTypeProductNotFound {
		t.Errorf("Expected ErrTypeProductNotFound, got %s", appErr.Type)
	}

	// Debe retornar los productos encontrados aunque algunos no existan
	if len(products) != 2 {
		t.Errorf("Expected 2 found products, got %d", len(products))
	}
}

func TestProductUseCase_GetProductsByIDs_RepositoryError(t *testing.T) {
	// Arrange
	mockRepo := &MockProductRepository{
		products:      createMockProducts(),
		shouldError:   true,
		errorToReturn: domain.ErrProductFileNotFound,
	}
	useCase := NewProductUseCase(mockRepo)

	// Act
	ctx := context.Background()
	products, err := useCase.GetProductsByIDs(ctx, []string{"1"})

	// Assert
	if err == nil {
		t.Error("Expected repository error, got nil")
	}

	var appErr *domain.AppError
	if !errors.As(err, &appErr) {
		t.Error("Expected AppError type")
	}

	// Debe tener contexto agregado
	if appErr.Details == "" {
		t.Error("Expected error context to be added")
	}

	if products != nil {
		t.Error("Expected nil products on repository error")
	}
}