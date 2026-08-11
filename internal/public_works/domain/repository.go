package domain

import (
	"context"
)

type NameTerm struct {
	Name string
}
type GeoTerm struct {
	Lat    string
	Lon    string
	Radius string
}
type PublicWorksRepository interface {
	FindByNameContains(ctx context.Context, findTerms PaginatedQuery[NameTerm]) (Page[PublicWorks], error)
	FindByGeo(ctx context.Context, getTerms PaginatedQuery[GeoTerm]) (Page[PublicWorks], error)
	ExistsByContract(ctx context.Context, contract string) (bool, error)
	Store(ctx context.Context, pw PublicWorks) error
	BulkStore(ctx context.Context, pws []*PublicWorks) error
}
