package database_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/provisioner/database"
	mockprovisionerdatabase "github.com/jorgecabrera/cobre-cli/api/mocks/provisioner/database"
)

func TestExists(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient)
		then  func(t *testing.T, exists bool, err error)
	}{
		{
			name: "given a table that does not exist, when checking existence, then it must return false",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(nil, &types.ResourceNotFoundException{})
			},
			then: func(t *testing.T, exists bool, err error) {
				require.NoError(t, err)
				assert.False(t, exists)
			},
		},
		{
			name: "given an unexpected DescribeTable error, when checking existence, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(nil, errors.New("connection refused"))
			},
			then: func(t *testing.T, exists bool, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "given a table that exists with a matching team tag, when checking existence, then it must return true",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				tableArn := aws.String("arn:aws:dynamodb:us-east-1:123:table/users")
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(&awsdynamodb.DescribeTableOutput{
					Table: &types.TableDescription{TableArn: tableArn},
				}, nil)
				client.On("ListTagsOfResource", mock.Anything, &awsdynamodb.ListTagsOfResourceInput{
					ResourceArn: tableArn,
				}).Return(&awsdynamodb.ListTagsOfResourceOutput{
					Tags: []types.Tag{
						{Key: aws.String("team"), Value: aws.String("platform")},
					},
				}, nil)
			},
			then: func(t *testing.T, exists bool, err error) {
				require.NoError(t, err)
				assert.True(t, exists)
			},
		},
		{
			name: "given a table that exists with a different team tag, when checking existence, then it must return false",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				tableArn := aws.String("arn:aws:dynamodb:us-east-1:123:table/users")
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(&awsdynamodb.DescribeTableOutput{
					Table: &types.TableDescription{TableArn: tableArn},
				}, nil)
				client.On("ListTagsOfResource", mock.Anything, &awsdynamodb.ListTagsOfResourceInput{
					ResourceArn: tableArn,
				}).Return(&awsdynamodb.ListTagsOfResourceOutput{
					Tags: []types.Tag{
						{Key: aws.String("team"), Value: aws.String("other")},
					},
				}, nil)
			},
			then: func(t *testing.T, exists bool, err error) {
				require.NoError(t, err)
				assert.False(t, exists)
			},
		},
		{
			name: "given a ListTagsOfResource error, when checking existence, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				tableArn := aws.String("arn:aws:dynamodb:us-east-1:123:table/users")
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(&awsdynamodb.DescribeTableOutput{
					Table: &types.TableDescription{TableArn: tableArn},
				}, nil)
				client.On("ListTagsOfResource", mock.Anything, &awsdynamodb.ListTagsOfResourceInput{
					ResourceArn: tableArn,
				}).Return(nil, errors.New("tags unavailable"))
			},
			then: func(t *testing.T, exists bool, err error) {
				require.Error(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			client := mockprovisionerdatabase.NewMockDynamoDBClient(t)
			repo := database.New(client)

			// given
			tc.given(t, client)

			// when
			exists, err := repo.Exists(context.Background(), "users", "platform")

			// then
			tc.then(t, exists, err)
			client.AssertExpectations(t)
		})
	}
}

func TestCreate(t *testing.T) {
	testCases := []struct {
		name  string
		input domain.Table
		given func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient)
		then  func(t *testing.T, err error)
	}{
		{
			name:  "given a table without sort key or team, when creating, then it must succeed",
			input: domain.Table{Name: "orders", BillingMode: string(types.BillingModePayPerRequest), PartitionKey: "id"},
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("CreateTable", mock.Anything, &awsdynamodb.CreateTableInput{
					TableName:   aws.String("orders"),
					BillingMode: types.BillingModePayPerRequest,
					KeySchema: []types.KeySchemaElement{
						{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash},
					},
					AttributeDefinitions: []types.AttributeDefinition{
						{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeS},
					},
				}).Return(&awsdynamodb.CreateTableOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a table with sort key and team tag, when creating, then it must succeed",
			input: domain.Table{Name: "events", BillingMode: string(types.BillingModePayPerRequest), PartitionKey: "pk", SortKey: "sk", Team: "platform"},
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("CreateTable", mock.Anything, &awsdynamodb.CreateTableInput{
					TableName:   aws.String("events"),
					BillingMode: types.BillingModePayPerRequest,
					KeySchema: []types.KeySchemaElement{
						{AttributeName: aws.String("pk"), KeyType: types.KeyTypeHash},
						{AttributeName: aws.String("sk"), KeyType: types.KeyTypeRange},
					},
					AttributeDefinitions: []types.AttributeDefinition{
						{AttributeName: aws.String("pk"), AttributeType: types.ScalarAttributeTypeS},
						{AttributeName: aws.String("sk"), AttributeType: types.ScalarAttributeTypeS},
					},
					Tags: []types.Tag{
						{Key: aws.String("team"), Value: aws.String("platform")},
					},
				}).Return(&awsdynamodb.CreateTableOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a CreateTable error, when creating, then it must propagate the error",
			input: domain.Table{Name: "orders", BillingMode: string(types.BillingModePayPerRequest), PartitionKey: "id"},
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("CreateTable", mock.Anything, &awsdynamodb.CreateTableInput{
					TableName:   aws.String("orders"),
					BillingMode: types.BillingModePayPerRequest,
					KeySchema: []types.KeySchemaElement{
						{AttributeName: aws.String("id"), KeyType: types.KeyTypeHash},
					},
					AttributeDefinitions: []types.AttributeDefinition{
						{AttributeName: aws.String("id"), AttributeType: types.ScalarAttributeTypeS},
					},
				}).Return(nil, errors.New("table already exists"))
			},
			then: func(t *testing.T, err error) {
				require.Error(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			client := mockprovisionerdatabase.NewMockDynamoDBClient(t)
			repo := database.New(client)

			// given
			tc.given(t, client)

			// when
			err := repo.Create(context.Background(), tc.input)

			// then
			tc.then(t, err)
			client.AssertExpectations(t)
		})
	}
}

func TestDelete(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient)
		then  func(t *testing.T, err error)
	}{
		{
			name: "given an existing table, when deleting, then it must succeed",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("DeleteTable", mock.Anything, &awsdynamodb.DeleteTableInput{
					TableName: aws.String("orders"),
				}).Return(&awsdynamodb.DeleteTableOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "given a DeleteTable error, when deleting, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("DeleteTable", mock.Anything, &awsdynamodb.DeleteTableInput{
					TableName: aws.String("orders"),
				}).Return(nil, errors.New("table not found"))
			},
			then: func(t *testing.T, err error) {
				require.Error(t, err)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			client := mockprovisionerdatabase.NewMockDynamoDBClient(t)
			repo := database.New(client)

			// given
			tc.given(t, client)

			// when
			err := repo.Delete(context.Background(), "orders")

			// then
			tc.then(t, err)
			client.AssertExpectations(t)
		})
	}
}

func TestList(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient)
		then  func(t *testing.T, tables []domain.Table, err error)
	}{
		{
			name: "given tables with team tags, when listing, then it must return tables with name and team",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("ListTables", mock.Anything, &awsdynamodb.ListTablesInput{}).Return(
					&awsdynamodb.ListTablesOutput{TableNames: []string{"users"}}, nil,
				)
				tableArn := aws.String("arn:aws:dynamodb:us-east-1:123:table/users")
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(&awsdynamodb.DescribeTableOutput{
					Table: &types.TableDescription{TableArn: tableArn},
				}, nil)
				client.On("ListTagsOfResource", mock.Anything, &awsdynamodb.ListTagsOfResourceInput{
					ResourceArn: tableArn,
				}).Return(&awsdynamodb.ListTagsOfResourceOutput{
					Tags: []types.Tag{{Key: aws.String("team"), Value: aws.String("platform")}},
				}, nil)
			},
			then: func(t *testing.T, tables []domain.Table, err error) {
				require.NoError(t, err)
				require.Len(t, tables, 1)
				assert.Equal(t, "users", tables[0].Name)
				assert.Equal(t, "platform", tables[0].Team)
			},
		},
		{
			name: "given a ListTables error, when listing, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("ListTables", mock.Anything, &awsdynamodb.ListTablesInput{}).Return(
					nil, errors.New("service unavailable"),
				)
			},
			then: func(t *testing.T, tables []domain.Table, err error) {
				require.Error(t, err)
				assert.Nil(t, tables)
			},
		},
		{
			name: "given a DescribeTable error during listing, when listing, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("ListTables", mock.Anything, &awsdynamodb.ListTablesInput{}).Return(
					&awsdynamodb.ListTablesOutput{TableNames: []string{"users"}}, nil,
				)
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(nil, errors.New("describe failed"))
			},
			then: func(t *testing.T, tables []domain.Table, err error) {
				require.Error(t, err)
				assert.Nil(t, tables)
			},
		},
		{
			name: "given a ListTagsOfResource error during listing, when listing, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerdatabase.MockDynamoDBClient) {
				client.On("ListTables", mock.Anything, &awsdynamodb.ListTablesInput{}).Return(
					&awsdynamodb.ListTablesOutput{TableNames: []string{"users"}}, nil,
				)
				tableArn := aws.String("arn:aws:dynamodb:us-east-1:123:table/users")
				client.On("DescribeTable", mock.Anything, &awsdynamodb.DescribeTableInput{
					TableName: aws.String("users"),
				}).Return(&awsdynamodb.DescribeTableOutput{
					Table: &types.TableDescription{TableArn: tableArn},
				}, nil)
				client.On("ListTagsOfResource", mock.Anything, &awsdynamodb.ListTagsOfResourceInput{
					ResourceArn: tableArn,
				}).Return(nil, errors.New("tags unavailable"))
			},
			then: func(t *testing.T, tables []domain.Table, err error) {
				require.Error(t, err)
				assert.Nil(t, tables)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			client := mockprovisionerdatabase.NewMockDynamoDBClient(t)
			repo := database.New(client)

			// given
			tc.given(t, client)

			// when
			tables, err := repo.List(context.Background())

			// then
			tc.then(t, tables, err)
			client.AssertExpectations(t)
		})
	}
}
