package usecase

import (
	"api-go-getitems/internal/domain"
	"log"
)

type ProductUseCase struct {
	productRepo domain.ProductRepository
}

func NewProductUseCase(repo domain.ProductRepository) *ProductUseCase {
	return &ProductUseCase{productRepo: repo}
}
func (p *ProductUseCase) GetProducts() (map[string]domain.Product, error) {
	products, err := p.productRepo.GetProducts()
	if err != nil {
		log.Printf("Error getting products: %v", err)
		return nil, err
	}

	return products, nil
}

func (p *ProductUseCase) GetProductsByIDs(ids []string) ([]domain.Product, error) {
	products, err := p.productRepo.GetProductsByIDs(ids)
	if err != nil {
		log.Printf("Error getting products by IDs: %v", err)
		return nil, err
	}

	return products, nil
}
