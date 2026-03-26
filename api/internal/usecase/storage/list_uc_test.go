package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/storage"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

func TestListBucketsUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucstorage.ListBucketsOutput, err error)
	}{
		{
			name: "given existing buckets, when listing buckets, then it must return items with name and team",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return([]domain.Bucket{
					{Name: "assets", Team: "media"},
					{Name: "logs", Team: "platform"},
				}, nil)
			},
			then: func(t *testing.T, out ucstorage.ListBucketsOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, []ucstorage.BucketItem{
					{Name: "assets", Team: "media"},
					{Name: "logs", Team: "platform"},
				}, out.Items)
			},
		},
		{
			name: "given the repository returns nil, when listing buckets, then it must return an empty list",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return(nil, nil)
			},
			then: func(t *testing.T, out ucstorage.ListBucketsOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, []ucstorage.BucketItem{}, out.Items)
			},
		},
		{
			name: "given the repository fails, when listing buckets, then it must return an error",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return(nil, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucstorage.ListBucketsOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Items)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucstorage.NewListBucketsUC(repo)

			// given
			tc.given(t, repo)

			// when
			out, err := uc.Invoke(context.Background(), ucstorage.ListBucketsInput{})

			// then
			tc.then(t, out, err)
			repo.AssertExpectations(t)
		})
	}
}
