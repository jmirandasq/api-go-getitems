package usecase

import (
	"api-go-getitems/internal/domain"
	"errors"
	"strings"
)

type ProductUseCase struct {
	productRepo domain.ProductRepository
}

func NewProductUseCase(repo domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{productRepo: repo}
}
func (p *ProductUseCase) GetProductsByIDs(ids []string) ([]domain.Product, error) {

	if len(ids) == 0 {
		return nil, domain.ErrEmptyProductIDs
	}

	for _, id := range ids {
		if strings.TrimSpace(id) == "" {
			return nil, domain.ErrInvalidProductID
		}
	}

	products, err := p.productRepo.GetProductsByIDs(ids)
	if err != nil {
		var appErr *domain.AppError
		if errors.As(err, &appErr) {
			return nil, appErr.WithContext("use_case:get_products_by_ids")
		}
		return nil, err
	}

	return products, nil
}
