package storage

import (
	"context"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	"github.com/jorgecabrera/cobre-cli/api/internal/usecase"
)

type ListBucketsInput struct{}

type BucketItem struct {
	Name string
	Team string
}

type ListBucketsOutput struct {
	Items []BucketItem
}

type ListBucketsUC struct {
	repository domain.Repository
}

func NewListBucketsUC(r domain.Repository) usecase.UseCase[ListBucketsInput, ListBucketsOutput] {
	return &ListBucketsUC{repository: r}
}

func (uc *ListBucketsUC) Invoke(ctx context.Context, input ListBucketsInput) (ListBucketsOutput, error) {
	buckets, err := uc.repository.List(ctx)
	if err != nil {
		return ListBucketsOutput{}, err
	}

	items := make([]BucketItem, len(buckets))
	for i, b := range buckets {
		items[i] = BucketItem{Name: b.Name, Team: b.Team}
	}

	return ListBucketsOutput{Items: items}, nil
}
