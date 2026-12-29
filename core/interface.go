package core

import "context"

type Generate interface {
	nextID(ctx context.Context, st ServiceType) (int64, error)
}

type Loader interface {
	workID(ctx context.Context) (int64, error)
}
