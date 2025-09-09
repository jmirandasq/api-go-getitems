package persistence

import (
	"api-go-getitems/internal/domain"
	"encoding/json"
	"log"
	"os"
)

type JSONStorage struct {
	FilePath string
}

func NewJSONStorage(filePath string) *JSONStorage {
	return &JSONStorage{FilePath: filePath}
}

func (s *JSONStorage) GetProducts() (map[string]domain.Product, error) {
	file, err := os.Open(s.FilePath)
	if err != nil {
		log.Printf("Error opening file: %v", err)
		return nil, err
	}
	defer file.Close()

	var products map[string]domain.Product
	decoder := json.NewDecoder(file)
	if err := decoder.Decode(&products); err != nil {
		log.Printf("Error decoding JSON: %v", err)
		return nil, err
	}

	return products, nil
}
func (s *JSONStorage) GetProductsByIDs(ids []string) ([]domain.Product, error) {
	productsInFile, err := s.GetProducts()
	if err != nil {
		log.Printf("Error getting products: %v", err)
		return nil, err
	}

	var products []domain.Product
	for _, id := range ids {
		value, exists := productsInFile[id]
		if exists {
			products = append(products, value)
		}
	}

	return products, nil
}
