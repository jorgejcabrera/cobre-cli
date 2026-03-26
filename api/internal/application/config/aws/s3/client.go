package s3

import (
	"context"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	awsconfig "github.com/aws/aws-sdk-go-v2/config"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
)

// NewS3Client builds an S3 client from the ambient AWS config.
// When AWS_ENDPOINT_URL is set (e.g. http://localhost:4566) it points the
// client to that endpoint, allowing local development against LocalStack.
func NewS3Client(ctx context.Context) (*awss3.Client, error) {
	cfg, err := awsconfig.LoadDefaultConfig(ctx)
	if err != nil {
		return nil, err
	}

	opts := []func(*awss3.Options){}
	if endpoint := os.Getenv("AWS_ENDPOINT_URL"); endpoint != "" {
		opts = append(opts, func(o *awss3.Options) {
			o.BaseEndpoint = aws.String(endpoint)
			o.UsePathStyle = true
		})
	}

	return awss3.NewFromConfig(cfg, opts...), nil
}
