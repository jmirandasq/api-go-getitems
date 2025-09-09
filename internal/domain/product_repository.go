package domain

type ProductRepository interface {
	Get() (map[string]Product, error)
}
