package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/storage"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

func TestCreateBucketUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucstorage.CreateBucketInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucstorage.CreateBucketOutput, err error)
	}{
		{
			name: "given a valid input, when creating a bucket, then it must return the created bucket name",
			input: ucstorage.CreateBucketInput{
				Name: "media-assets",
				Team: "platform",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "media-assets", "platform").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Bucket{
					Name: "media-assets",
					Team: "platform",
				}).Return(nil)
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "media-assets", out.Name)
			},
		},
		{
			name: "given a bucket that already exists for the same team, when creating, then it must return an already_exists error",
			input: ucstorage.CreateBucketInput{
				Name: "media-assets",
				Team: "platform",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "media-assets", "platform").Return(true, nil)
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeAlreadyExists, appErr.Code)
				assert.Empty(t, out.Name)
			},
		},
		{
			name: "given the repository fails on existence check, when creating, then it must return an error",
			input: ucstorage.CreateBucketInput{
				Name: "media-assets",
				Team: "platform",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "media-assets", "platform").Return(false, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name: "given the repository fails on create, when creating a bucket, then it must return an error",
			input: ucstorage.CreateBucketInput{
				Name: "media-assets",
				Team: "platform",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "media-assets", "platform").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Bucket{
					Name: "media-assets",
					Team: "platform",
				}).Return(errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucstorage.NewCreateBucketUC(repo)

			// given
			tc.given(t, repo)

			// when
			out, err := uc.Invoke(context.Background(), tc.input)

			// then
			tc.then(t, out, err)
			repo.AssertExpectations(t)
		})
	}
}
