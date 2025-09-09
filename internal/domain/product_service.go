package domain

type ProductService interface {
	GetProducts() (map[string]Product, error)
}
