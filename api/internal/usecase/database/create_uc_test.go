package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	apperrors "github.com/jorgecabrera/cobre-cli/api/internal/application/errors"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	mockdomain "github.com/jorgecabrera/cobre-cli/api/mocks/domain/database"
	ucdb "github.com/jorgecabrera/cobre-cli/api/internal/usecase/database"
)

func TestCreateDatabaseUC_Invoke(t *testing.T) {
	testCases := []struct {
		name  string
		input ucdb.CreateDatabaseInput
		given func(t *testing.T, repo *mockdomain.MockRepository)
		then  func(t *testing.T, out ucdb.CreateDatabaseOutput, err error)
	}{
		{
			name: "given a valid input, when creating a database, then it must return the created database name",
			input: ucdb.CreateDatabaseInput{
				Name:         "users",
				PartitionKey: "id",
				BillingMode:  "PAY_PER_REQUEST",
				Team:         "balances",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "users", "balances").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Table{
					Name:         "users",
					PartitionKey: "id",
					BillingMode:  "PAY_PER_REQUEST",
					Team:         "balances",
				}).Return(nil)
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "users", out.Name)
			},
		},
		{
			name: "given a database that already exists for the same team, when creating, then it must return an already_exists error",
			input: ucdb.CreateDatabaseInput{
				Name:         "users",
				PartitionKey: "id",
				Team:         "balances",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "users", "balances").Return(true, nil)
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.Error(t, err)
				var appErr apperrors.AppError
				assert.ErrorAs(t, err, &appErr)
				assert.Equal(t, apperrors.CodeAlreadyExists, appErr.Code)
				assert.Empty(t, out.Name)
			},
		},
		{
			name: "given the repository fails on existence check, when creating, then it must return an error",
			input: ucdb.CreateDatabaseInput{
				Name:         "users",
				PartitionKey: "id",
				Team:         "balances",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "users", "balances").Return(false, errors.New("aws connection failed"))
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.Error(t, err)
				assert.Empty(t, out.Name)
			},
		},
		{
			name: "given no billing mode is provided, when creating a database, then it must default to PAY_PER_REQUEST",
			input: ucdb.CreateDatabaseInput{
				Name:         "orders",
				PartitionKey: "order_id",
				Team:         "payments",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "orders", "payments").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Table{
					Name:         "orders",
					PartitionKey: "order_id",
					BillingMode:  "PAY_PER_REQUEST",
					Team:         "payments",
				}).Return(nil)
			},
			then: func(t *testing.T, out ucdb.CreateDatabaseOutput, err error) {
				assert.NoError(t, err)
				assert.Equal(t, "orders", out.Name)
			},
		},
		{
			name: "given the repository fails on create, when creating a database, then it must return an error",
			input: ucdb.CreateDatabaseInput{
				Name:         "users",
				PartitionKey: "id",
				Team:         "balances",
			},
			given: func(t *testing.T, repo *mockdomain.MockRepository) {
				repo.On("Exists", mock.Anything, "users", "balances").Return(false, nil)
				repo.On("Create", mock.Anything, domain.Table{
					Name:         "users",
					PartitionKey: "id",
					BillingMode:  "PAY_PER_REQUEST",
					Team:         "balances",
				}).Return(errors.New("aws connection failed"))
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

			// setup
			repo := mockdomain.NewMockRepository(t)
			uc := ucdb.NewCreateDatabaseUC(repo)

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
