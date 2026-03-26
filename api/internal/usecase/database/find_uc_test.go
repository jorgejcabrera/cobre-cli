package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/database"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

func TestFindDatabaseUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucdb.FindDatabaseInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucdb.FindDatabaseOutput, err error)
	}{
		{
			name:  "given an existing resource for the team, when finding, then it must return exists=true",
			input: ucdb.FindDatabaseInput{Name: "users", Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "users", "balances").Return(true, nil)
			},
			then: func(t *testing.T, out ucdb.FindDatabaseOutput, err error) {
				assert.NoError(t, err)
				assert.True(t, out.Exists)
			},
		},
		{
			name:  "given a non-existing resource, when finding, then it must return exists=false",
			input: ucdb.FindDatabaseInput{Name: "orders", Team: "payments"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "orders", "payments").Return(false, nil)
			},
			then: func(t *testing.T, out ucdb.FindDatabaseOutput, err error) {
				assert.NoError(t, err)
				assert.False(t, out.Exists)
			},
		},
		{
			name:  "given the repository fails, when finding, then it must return an error",
			input: ucdb.FindDatabaseInput{Name: "users", Team: "balances"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "users", "balances").Return(false, errors.New("aws connection failed"))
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

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucdb.NewFindDatabaseUC(repo)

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
