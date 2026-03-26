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

func TestFindBucketUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucstorage.FindBucketInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucstorage.FindBucketOutput, err error)
	}{
		{
			name:  "given an existing resource for the team, when finding, then it must return exists=true",
			input: ucstorage.FindBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "assets", "media").Return(true, nil)
			},
			then: func(t *testing.T, out ucstorage.FindBucketOutput, err error) {
				assert.NoError(t, err)
				assert.True(t, out.Exists)
			},
		},
		{
			name:  "given a non-existing resource, when finding, then it must return exists=false",
			input: ucstorage.FindBucketInput{Name: "backups", Team: "platform"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "backups", "platform").Return(false, nil)
			},
			then: func(t *testing.T, out ucstorage.FindBucketOutput, err error) {
				assert.NoError(t, err)
				assert.False(t, out.Exists)
			},
		},
		{
			name:  "given the repository fails, when finding, then it must return an error",
			input: ucstorage.FindBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "assets", "media").Return(false, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucstorage.FindBucketOutput, err error) {
				assert.Error(t, err)
				assert.False(t, out.Exists)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucstorage.NewFindBucketUC(repo)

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
