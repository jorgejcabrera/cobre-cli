package storage

import "context"

// Repository defines the contract for storage resource operations.
type Repository interface {
	Exists(ctx context.Context, name, team string) (bool, error)
	Create(ctx context.Context, bucket Bucket) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context) ([]Bucket, error)
}
