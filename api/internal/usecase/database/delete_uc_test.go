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

func TestDeleteDatabaseUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucdb.DeleteDatabaseInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, err error)
	}{
		{
			name:  "given an existing database, when deleting it, then it must be deleted successfully",
			input: ucdb.DeleteDatabaseInput{Name: "users"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Delete", mock.Anything, "users").Return(nil)
			},
			then: func(t *testing.T, err error) {
				assert.NoError(t, err)
			},
		},
		{
			name:  "given the repository fails, when deleting a database, then it must return an error",
			input: ucdb.DeleteDatabaseInput{Name: "users"},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Delete", mock.Anything, "users").Return(errors.New("aws connection failed"))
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
			uc := ucdb.NewDeleteDatabaseUC(repo)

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
