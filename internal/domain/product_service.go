package domain

type ProductService interface {
	GetProductsByIDs(ids []string) ([]Product, error)
}
