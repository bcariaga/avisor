package domain

import "context"

type Repository interface {
	GetByKey(ctx context.Context, key string) (*Identity, error)
	Create(ctx context.Context, identity Identity) (*Identity, error)
	SaveAccess(ctx context.Context, access Access) (*Access, error)
}
