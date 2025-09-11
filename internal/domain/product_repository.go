package domain

type ProductRepository interface {
	GetProductsByIDs(ids []string) ([]Product, error)
}
