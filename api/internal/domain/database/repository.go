package database

import "context"

// Repository defines the contract for database resource operations.
type Repository interface {
	Exists(ctx context.Context, name, team string) (bool, error)
	Create(ctx context.Context, table Table) error
	Delete(ctx context.Context, name string) error
	List(ctx context.Context) ([]Table, error)
}
