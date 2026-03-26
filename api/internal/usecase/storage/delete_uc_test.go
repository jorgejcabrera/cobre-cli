package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/storage"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

func TestDeleteBucketUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucstorage.DeleteBucketInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, err error)
	}{
		{
			name:  "given an existing bucket, when deleting, then it must succeed",
			input: ucstorage.DeleteBucketInput{Name: "media-assets"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Delete", mock.Anything, "media-assets").Return(nil)
			},
			then: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:  "given the repository fails, when deleting, then it must return an error",
			input: ucstorage.DeleteBucketInput{Name: "media-assets"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Delete", mock.Anything, "media-assets").Return(errors.New("aws connection failed"))
			},
			then: func(t *testing.T, err error) {
				assert.Error(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucstorage.NewDeleteBucketUC(repo)

			// given
			tc.given(t, repo)

			// when
			_, err := uc.Invoke(context.Background(), tc.input)

			// then
			tc.then(t, err)
			repo.AssertExpectations(t)
		})
	}
}
