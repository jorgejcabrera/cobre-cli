package storageactivity_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	storageactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/storage"
	mockstorage "github.com/jorgecabrera/cobre-cli/api/mocks/usecase/storage"
	ucstorage "github.com/jorgecabrera/cobre-cli/api/internal/usecase/storage"
)

func TestActivities_CreateBucket(t *testing.T) {
	testCases := []struct {
		name  string
		input ucstorage.CreateBucketInput
		given func(t *testing.T, uc *mockstorage.MockCreateBucketUC)
		then  func(t *testing.T, out ucstorage.CreateBucketOutput, err error)
	}{
		{
			name:  "given a valid input, when creating, then it must delegate to the use case and return the output",
			input: ucstorage.CreateBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, uc *mockstorage.MockCreateBucketUC) {
				uc.On("Invoke", mock.Anything, ucstorage.CreateBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.CreateBucketOutput{Name: "assets"}, nil)
			},
			then: func(t *testing.T, out ucstorage.CreateBucketOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "assets", out.Name)
			},
		},
		{
			name:  "given the use case fails, when creating, then it must propagate the error",
			input: ucstorage.CreateBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, uc *mockstorage.MockCreateBucketUC) {
				uc.On("Invoke", mock.Anything, ucstorage.CreateBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.CreateBucketOutput{}, errors.New("provision failed"))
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

			createUC := mockstorage.NewMockCreateBucketUC(t)
			findUC := mockstorage.NewMockFindBucketUC(t)
			activities := storageactivity.New(createUC, findUC)

			tc.given(t, createUC)

			out, err := activities.CreateBucket(context.Background(), tc.input)

			tc.then(t, out, err)
		})
	}
}

func TestActivities_FindBucket(t *testing.T) {
	testCases := []struct {
		name  string
		input ucstorage.FindBucketInput
		given func(t *testing.T, uc *mockstorage.MockFindBucketUC)
		then  func(t *testing.T, out ucstorage.FindBucketOutput, err error)
	}{
		{
			name:  "given an existing resource, when finding, then it must return exists=true",
			input: ucstorage.FindBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, uc *mockstorage.MockFindBucketUC) {
				uc.On("Invoke", mock.Anything, ucstorage.FindBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.FindBucketOutput{Exists: true}, nil)
			},
			then: func(t *testing.T, out ucstorage.FindBucketOutput, err error) {
				assert.NoError(t, err)
				assert.True(t, out.Exists)
			},
		},
		{
			name:  "given the use case fails, when finding, then it must propagate the error",
			input: ucstorage.FindBucketInput{Name: "assets", Team: "media"},
			given: func(t *testing.T, uc *mockstorage.MockFindBucketUC) {
				uc.On("Invoke", mock.Anything, ucstorage.FindBucketInput{Name: "assets", Team: "media"}).
					Return(ucstorage.FindBucketOutput{}, errors.New("aws error"))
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

			createUC := mockstorage.NewMockCreateBucketUC(t)
			findUC := mockstorage.NewMockFindBucketUC(t)
			activities := storageactivity.New(createUC, findUC)

			tc.given(t, findUC)

			out, err := activities.FindBucket(context.Background(), tc.input)

			tc.then(t, out, err)
		})
	}
}
