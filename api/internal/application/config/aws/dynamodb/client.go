package dynamodb

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awsdynamodb "github.com/aws/aws-sdk-go-v2/service/dynamodb"
)

// NewDynamoDbClient builds a DynamoDB client from the ambient AWS config.
// When AWS_ENDPOINT_URL is set (e.g. http://localhost:4566) it points the
// client to that endpoint, allowing local development against LocalStack.
func NewDynamoDbClient(ctx context.Context) (*awsdynamodb.Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	opts := []func(*awsdynamodb.Options){}
	if endpoint := os.Getenv("AWS_ENDPOINT_URL"); endpoint != "" {
		opts = append(opts, func(o *awsdynamodb.Options) {
			o.BaseEndpoint = aws.String(endpoint)
		})
	}

	return awsdynamodb.NewFromConfig(cfg, opts...), nil
}
