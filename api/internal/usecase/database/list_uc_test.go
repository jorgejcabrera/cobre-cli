package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/database"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

func TestListDatabasesUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucdb.ListDatabasesOutput, err error)
	}{
		{
			name: "given existing databases, when listing databases, then it must return items with name and team",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return([]domain.Table{
					{Name: "users", Team: "balances"},
					{Name: "orders", Team: "payments"},
				}, nil)
			},
			then: func(t *testing.T, out ucdb.ListDatabasesOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, []ucdb.DatabaseItem{
					{Name: "users", Team: "balances"},
					{Name: "orders", Team: "payments"},
				}, out.Items)
			},
		},
		{
			name: "given the repository returns nil, when listing databases, then it must return an empty list",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return(nil, nil)
			},
			then: func(t *testing.T, out ucdb.ListDatabasesOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, []ucdb.DatabaseItem{}, out.Items)
			},
		},
		{
			name: "given the repository fails, when listing databases, then it must return an error",
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("List", mock.Anything).Return(nil, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucdb.ListDatabasesOutput, err error) {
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
			uc := ucdb.NewListDatabasesUC(repo)

			// given
			tc.given(t, repo)

			// when
			out, err := uc.Invoke(context.Background(), ucdb.ListDatabasesInput{})

			// then
			tc.then(t, out, err)
			repo.AssertExpectations(t)
		})
	}
}
