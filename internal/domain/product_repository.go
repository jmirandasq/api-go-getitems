package domain

type ProductRepository interface {
	Get() ([]Product, error)
}
