package application

import (
	"context"
	"fmt"
	"os"

	"go.temporal.io/sdk/client"

	cfgdynamodb "github.com/jorgecabrera/cobre-cli/api/internal/application/config/aws/dynamodb"
	cfgs3 "github.com/jorgecabrera/cobre-cli/api/internal/application/config/aws/s3"
	cfgsqs "github.com/jorgecabrera/cobre-cli/api/internal/application/config/aws/sqs"
	domaindatabase "github.com/jorgecabrera/cobre-cli/api/internal/domain/database"
	domainqueue "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	domainstorage "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	infradb "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/provisioner/database"
	infraqueue "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/provisioner/queue"
	infrastorage "github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/provisioner/storage"
)

// Config holds all application-level settings loaded from the environment.
type Config struct {
	Addr            string // COBRE_API_ADDR
	AWSEndpointURL  string // AWS_ENDPOINT_URL  (e.g. http://localhost:4566 for LocalStack)
	AWSRegion       string // AWS_DEFAULT_REGION
	TemporalAddress string // TEMPORAL_ADDRESS
}

// LoadConfig reads configuration from environment variables and applies defaults.
func LoadConfig() Config {
	addr := os.Getenv("COBRE_API_ADDR")
	if addr == "" {
		addr = ":8080"
	}

	temporalAddr := os.Getenv("TEMPORAL_ADDRESS")
	if temporalAddr == "" {
		temporalAddr = "localhost:7233"
	}

	return Config{
		Addr:            addr,
		AWSEndpointURL:  os.Getenv("AWS_ENDPOINT_URL"),
		AWSRegion:       os.Getenv("AWS_DEFAULT_REGION"),
		TemporalAddress: temporalAddr,
	}
}

// deps holds the provisioners and infrastructure clients shared across the application.
type deps struct {
	database       domaindatabase.Repository
	queue          domainqueue.Repository
	storage        domainstorage.Repository
	temporalClient client.Client
}

// newDependencies initialises all infrastructure clients and returns the provisioners.
func newDependencies(cfg Config) (deps, error) {
	ctx := context.Background()

	dynamoClient, err := cfgdynamodb.NewDynamoDbClient(ctx)
	if err != nil {
		return deps{}, fmt.Errorf("failed to initialise DynamoDB client: %w", err)
	}

	sqsClient, err := cfgsqs.NewSQSClient(ctx)
	if err != nil {
		return deps{}, fmt.Errorf("failed to initialise SQS client: %w", err)
	}

	s3Client, err := cfgs3.NewS3Client(ctx)
	if err != nil {
		return deps{}, fmt.Errorf("failed to initialise S3 client: %w", err)
	}

	// Prefix with "passthrough:///" so gRPC uses Go's standard net.Dial instead of
	// its own DNS resolver, which has issues with Docker's internal DNS in v1.67.
	temporalClient, err := client.Dial(client.Options{
		HostPort: "passthrough:///" + cfg.TemporalAddress,
	})
	if err != nil {
		return deps{}, fmt.Errorf("failed to initialise Temporal client: %w", err)
	}

	return deps{
		database:       infradb.New(dynamoClient),
		queue:          infraqueue.New(sqsClient),
		storage:        infrastorage.New(s3Client),
		temporalClient: temporalClient,
	}, nil
}
