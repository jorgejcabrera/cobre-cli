package usecase

import "context"

// UseCase defines the contract for all application use cases.
// T is the input type, O is the output type.
type UseCase[T, O any] interface {
	Invoke(ctx context.Context, input T) (O, error)
}
