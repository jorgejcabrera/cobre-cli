package databaseactivity_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	databaseactivity "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/temporal/activity/database"
	mockdb "github.com/jorgecabrera/cobre-cli/api/mocks/usecase/database"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

func TestActivities_CreateDatabase(t *testing.T) {
	testCases := []struct {
		name  string
		input ucdb.CreateDatabaseInput
		given func(t *testing.T, uc *mockdb.MockCreateDatabaseUC)
		then  func(t *testing.T, out ucdb.CreateDatabaseOutput, err error)
	}{
		{
			name:  "given a valid input, when creating, then it must delegate to the use case and return the output",
			input: ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"},
			given: func(t *testing.T, uc *mockdb.MockCreateDatabaseUC) {
				uc.On("Invoke", mock.Anything, ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"}).
					Return(ucdb.CreateDatabaseOutput{Name: "users"}, nil)
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "users", out.Name)
			},
		},
		{
			name:  "given the use case fails, when creating, then it must propagate the error",
			input: ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"},
			given: func(t *testing.T, uc *mockdb.MockCreateDatabaseUC) {
				uc.On("Invoke", mock.Anything, ucdb.CreateDatabaseInput{Name: "users", PartitionKey: "id", Team: "balances"}).
					Return(ucdb.CreateDatabaseOutput{}, errors.New("provision failed"))
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			createUC := mockdb.NewMockCreateDatabaseUC(t)
			findUC := mockdb.NewMockFindDatabaseUC(t)
			activities := databaseactivity.New(createUC, findUC)

			tc.given(t, createUC)

			out, err := activities.CreateDatabase(context.Background(), tc.input)

			tc.then(t, out, err)
		})
	}
}

func TestActivities_FindDatabase(t *testing.T) {
	testCases := []struct {
		name  string
		input ucdb.FindDatabaseInput
		given func(t *testing.T, uc *mockdb.MockFindDatabaseUC)
		then  func(t *testing.T, out ucdb.FindDatabaseOutput, err error)
	}{
		{
			name:  "given an existing resource, when finding, then it must return exists=true",
			input: ucdb.FindDatabaseInput{Name: "users", Team: "balances"},
			given: func(t *testing.T, uc *mockdb.MockFindDatabaseUC) {
				uc.On("Invoke", mock.Anything, ucdb.FindDatabaseInput{Name: "users", Team: "balances"}).
					Return(ucdb.FindDatabaseOutput{Exists: true}, nil)
			},
			then: func(t *testing.T, out ucdb.FindDatabaseOutput, err error) {
				assert.NoError(t, err)
				assert.True(t, out.Exists)
			},
		},
		{
			name:  "given the use case fails, when finding, then it must propagate the error",
			input: ucdb.FindDatabaseInput{Name: "users", Team: "balances"},
			given: func(t *testing.T, uc *mockdb.MockFindDatabaseUC) {
				uc.On("Invoke", mock.Anything, ucdb.FindDatabaseInput{Name: "users", Team: "balances"}).
					Return(ucdb.FindDatabaseOutput{}, errors.New("aws error"))
			},
			then: func(t *testing.T, out ucdb.FindDatabaseOutput, err error) {
				assert.Error(t, err)
				assert.False(t, out.Exists)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			createUC := mockdb.NewMockCreateDatabaseUC(t)
			findUC := mockdb.NewMockFindDatabaseUC(t)
			activities := databaseactivity.New(createUC, findUC)

			tc.given(t, findUC)

			out, err := activities.FindDatabase(context.Background(), tc.input)

			tc.then(t, out, err)
		})
	}
}
