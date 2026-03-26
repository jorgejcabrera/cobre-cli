package database

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
	"github.com/aws/aws-sdk-go-v2/service/dynamodb/types"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
)

// Provisioner implements domain/database.Repository using AWS DynamoDB.
type Provisioner struct {
	client DynamoDBClient
}

func New(client DynamoDBClient) domain.Repository {
	return &Provisioner{client: client}
}

func (p *Provisioner) Exists(ctx context.Context, name, team string) (bool, error) {
	out, err := p.client.DescribeTable(ctx, &awsdynamodb.DescribeTableInput{
		TableName: aws.String(name),
	})
	if err != nil {
		var notFound *types.ResourceNotFoundException
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}

	tagsOut, err := p.client.ListTagsOfResource(ctx, &awsdynamodb.ListTagsOfResourceInput{
		ResourceArn: out.Table.TableArn,
	})
	if err != nil {
		return false, err
	}

	for _, tag := range tagsOut.Tags {
		if aws.ToString(tag.Key) == "team" && aws.ToString(tag.Value) == team {
			return true, nil
		}
	}
	return false, nil
}

func (p *Provisioner) Create(ctx context.Context, table domain.Table) error {
	input := &awsdynamodb.CreateTableInput{
		TableName:   aws.String(table.Name),
		BillingMode: types.BillingMode(table.BillingMode),
		KeySchema: []types.KeySchemaElement{
			{
				AttributeName: aws.String(table.PartitionKey),
				KeyType:       types.KeyTypeHash,
			},
		},
		AttributeDefinitions: []types.AttributeDefinition{
			{
				AttributeName: aws.String(table.PartitionKey),
				AttributeType: types.ScalarAttributeTypeS,
			},
		},
	}

	if table.SortKey != "" {
		input.KeySchema = append(input.KeySchema, types.KeySchemaElement{
			AttributeName: aws.String(table.SortKey),
			KeyType:       types.KeyTypeRange,
		})
		input.AttributeDefinitions = append(input.AttributeDefinitions, types.AttributeDefinition{
			AttributeName: aws.String(table.SortKey),
			AttributeType: types.ScalarAttributeTypeS,
		})
	}

	if table.Team != "" {
		input.Tags = []types.Tag{
			{Key: aws.String("team"), Value: aws.String(table.Team)},
		}
	}

	_, err := p.client.CreateTable(ctx, input)
	return err
}

func (p *Provisioner) Delete(ctx context.Context, name string) error {
	_, err := p.client.DeleteTable(ctx, &awsdynamodb.DeleteTableInput{
		TableName: aws.String(name),
	})
	return err
}

func (p *Provisioner) List(ctx context.Context) ([]domain.Table, error) {
	out, err := p.client.ListTables(ctx, &awsdynamodb.ListTablesInput{})
	if err != nil {
		return nil, err
	}

	tables := make([]domain.Table, 0, len(out.TableNames))
	for _, name := range out.TableNames {
		descOut, err := p.client.DescribeTable(ctx, &awsdynamodb.DescribeTableInput{
			TableName: aws.String(name),
		})
		if err != nil {
			return nil, err
		}

		tagsOut, err := p.client.ListTagsOfResource(ctx, &awsdynamodb.ListTagsOfResourceInput{
			ResourceArn: descOut.Table.TableArn,
		})
		if err != nil {
			return nil, err
		}

		team := ""
		for _, tag := range tagsOut.Tags {
			if aws.ToString(tag.Key) == "team" {
				team = aws.ToString(tag.Value)
				break
			}
		}
		tables = append(tables, domain.Table{Name: name, Team: team})
	}
	return tables, nil
}
