package domain

import "context"

type ProductRepository interface {
	GetProductsByIDs(ctx context.Context, ids []string) ([]Product, error)
}
