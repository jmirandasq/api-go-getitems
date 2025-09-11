package domain

import "context"

type ProductService interface {
	GetProductsByIDs(ctx context.Context, ids []string) ([]Product, error)
}
