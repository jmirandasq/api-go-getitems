package domain

type ProductRepository interface {
	GetProducts() (map[string]Product, error)
	GetProductsByIDs(ids []string) ([]Product, error)
}
