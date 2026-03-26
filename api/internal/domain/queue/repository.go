package queue

import "context"

// Repository defines the contract for queue resource operations.
type Repository interface {
	Exists(ctx context.Context, name, team string) (bool, error)
	Create(ctx context.Context, queue Queue) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context) ([]Queue, error)
}
