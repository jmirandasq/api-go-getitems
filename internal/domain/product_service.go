package domain

type ProductService interface {
	GetProducts() ([]Product, error)
}
