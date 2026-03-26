package queue_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/provisioner/queue"
	mockprovisionerqueue "github.com/jorgecabrera/cobre-cli/api/mocks/provisioner/queue"
)

func TestExists(t *testing.T) {
	queueURL := aws.String("https://sqs.us-east-1.amazonaws.com/123/my-queue")

	testCases := []struct {
		name  string
		given func(t *testing.T, client *mockprovisionerqueue.MockSQSClient)
		then  func(t *testing.T, exists bool, err error)
	}{
		{
			name: "given a queue that does not exist, when checking existence, then it must return false",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("my-queue"),
				}).Return(nil, &types.QueueDoesNotExist{})
			},
			then: func(t *testing.T, exists bool, err error) {
				require.NoError(t, err)
				assert.False(t, exists)
			},
		},
		{
			name: "given an unexpected GetQueueUrl error, when checking existence, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("my-queue"),
				}).Return(nil, errors.New("connection refused"))
			},
			then: func(t *testing.T, exists bool, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "given a queue that exists with a matching team tag, when checking existence, then it must return true",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("my-queue"),
				}).Return(&awssqs.GetQueueUrlOutput{QueueUrl: queueURL}, nil)
				client.On("ListQueueTags", mock.Anything, &awssqs.ListQueueTagsInput{
					QueueUrl: queueURL,
				}).Return(&awssqs.ListQueueTagsOutput{
					Tags: map[string]string{"team": "platform"},
				}, nil)
			},
			then: func(t *testing.T, exists bool, err error) {
				require.NoError(t, err)
				assert.True(t, exists)
			},
		},
		{
			name: "given a queue that exists with a different team tag, when checking existence, then it must return false",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("my-queue"),
				}).Return(&awssqs.GetQueueUrlOutput{QueueUrl: queueURL}, nil)
				client.On("ListQueueTags", mock.Anything, &awssqs.ListQueueTagsInput{
					QueueUrl: queueURL,
				}).Return(&awssqs.ListQueueTagsOutput{
					Tags: map[string]string{"team": "other"},
				}, nil)
			},
			then: func(t *testing.T, exists bool, err error) {
				require.NoError(t, err)
				assert.False(t, exists)
			},
		},
		{
			name: "given a ListQueueTags error, when checking existence, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("my-queue"),
				}).Return(&awssqs.GetQueueUrlOutput{QueueUrl: queueURL}, nil)
				client.On("ListQueueTags", mock.Anything, &awssqs.ListQueueTagsInput{
					QueueUrl: queueURL,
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
			client := mockprovisionerqueue.NewMockSQSClient(t)
			repo := queue.New(client)

			// given
			tc.given(t, client)

			// when
			exists, err := repo.Exists(context.Background(), "my-queue", "platform")

			// then
			tc.then(t, exists, err)
			client.AssertExpectations(t)
		})
	}
}

func TestCreate(t *testing.T) {
	testCases := []struct {
		name  string
		input domain.Queue
		given func(t *testing.T, client *mockprovisionerqueue.MockSQSClient)
		then  func(t *testing.T, err error)
	}{
		{
			name:  "given a simple queue, when creating, then it must succeed",
			input: domain.Queue{Name: "orders"},
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("CreateQueue", mock.Anything, &awssqs.CreateQueueInput{
					QueueName:  aws.String("orders"),
					Attributes: map[string]string{},
				}).Return(&awssqs.CreateQueueOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a FIFO queue, when creating, then it must set the FIFO attribute",
			input: domain.Queue{Name: "orders.fifo", IsFIFO: true},
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("CreateQueue", mock.Anything, &awssqs.CreateQueueInput{
					QueueName:  aws.String("orders.fifo"),
					Attributes: map[string]string{"FifoQueue": "true"},
				}).Return(&awssqs.CreateQueueOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a queue with a team tag, when creating, then it must set the team tag",
			input: domain.Queue{Name: "events", Team: "platform"},
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("CreateQueue", mock.Anything, &awssqs.CreateQueueInput{
					QueueName:  aws.String("events"),
					Attributes: map[string]string{},
					Tags:       map[string]string{"team": "platform"},
				}).Return(&awssqs.CreateQueueOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a queue with a DLQ, when creating, then it must resolve the ARN and set the redrive policy",
			input: domain.Queue{Name: "orders", DLQName: "orders-dlq"},
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				dlqURL := aws.String("https://sqs.us-east-1.amazonaws.com/123/orders-dlq")
				dlqARN := "arn:aws:sqs:us-east-1:123:orders-dlq"
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("orders-dlq"),
				}).Return(&awssqs.GetQueueUrlOutput{QueueUrl: dlqURL}, nil)
				client.On("GetQueueAttributes", mock.Anything, &awssqs.GetQueueAttributesInput{
					QueueUrl:       dlqURL,
					AttributeNames: []types.QueueAttributeName{types.QueueAttributeNameQueueArn},
				}).Return(&awssqs.GetQueueAttributesOutput{
					Attributes: map[string]string{
						string(types.QueueAttributeNameQueueArn): dlqARN,
					},
				}, nil)
				client.On("CreateQueue", mock.Anything, &awssqs.CreateQueueInput{
					QueueName: aws.String("orders"),
					Attributes: map[string]string{
						"RedrivePolicy": `{"maxReceiveCount":"3","deadLetterTargetArn":"` + dlqARN + `"}`,
					},
				}).Return(&awssqs.CreateQueueOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a DLQ GetQueueUrl error, when creating, then it must propagate the error",
			input: domain.Queue{Name: "orders", DLQName: "orders-dlq"},
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("orders-dlq"),
				}).Return(nil, errors.New("dlq not found"))
			},
			then: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "orders-dlq")
			},
		},
		{
			name:  "given a CreateQueue error, when creating, then it must propagate the error",
			input: domain.Queue{Name: "orders"},
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("CreateQueue", mock.Anything, &awssqs.CreateQueueInput{
					QueueName:  aws.String("orders"),
					Attributes: map[string]string{},
				}).Return(nil, errors.New("service unavailable"))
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
			client := mockprovisionerqueue.NewMockSQSClient(t)
			repo := queue.New(client)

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
	queueURL := aws.String("https://sqs.us-east-1.amazonaws.com/123/orders")

	testCases := []struct {
		name  string
		given func(t *testing.T, client *mockprovisionerqueue.MockSQSClient)
		then  func(t *testing.T, err error)
	}{
		{
			name: "given an existing queue, when deleting, then it must succeed",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("orders"),
				}).Return(&awssqs.GetQueueUrlOutput{QueueUrl: queueURL}, nil)
				client.On("DeleteQueue", mock.Anything, &awssqs.DeleteQueueInput{
					QueueUrl: queueURL,
				}).Return(&awssqs.DeleteQueueOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "given a GetQueueUrl error, when deleting, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("orders"),
				}).Return(nil, errors.New("queue not found"))
			},
			then: func(t *testing.T, err error) {
				require.Error(t, err)
				assert.Contains(t, err.Error(), "orders")
			},
		},
		{
			name: "given a DeleteQueue error, when deleting, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("GetQueueUrl", mock.Anything, &awssqs.GetQueueUrlInput{
					QueueName: aws.String("orders"),
				}).Return(&awssqs.GetQueueUrlOutput{QueueUrl: queueURL}, nil)
				client.On("DeleteQueue", mock.Anything, &awssqs.DeleteQueueInput{
					QueueUrl: queueURL,
				}).Return(nil, errors.New("delete failed"))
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
			client := mockprovisionerqueue.NewMockSQSClient(t)
			repo := queue.New(client)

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
		given func(t *testing.T, client *mockprovisionerqueue.MockSQSClient)
		then  func(t *testing.T, queues []domain.Queue, err error)
	}{
		{
			name: "given queues with team tags, when listing, then it must return queues with name and team",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("ListQueues", mock.Anything, &awssqs.ListQueuesInput{}).Return(
					&awssqs.ListQueuesOutput{
						QueueUrls: []string{
							"https://sqs.us-east-1.amazonaws.com/123/orders",
							"https://sqs.us-east-1.amazonaws.com/123/events",
						},
					}, nil,
				)
				client.On("ListQueueTags", mock.Anything, &awssqs.ListQueueTagsInput{
					QueueUrl: aws.String("https://sqs.us-east-1.amazonaws.com/123/orders"),
				}).Return(&awssqs.ListQueueTagsOutput{Tags: map[string]string{"team": "payments"}}, nil)
				client.On("ListQueueTags", mock.Anything, &awssqs.ListQueueTagsInput{
					QueueUrl: aws.String("https://sqs.us-east-1.amazonaws.com/123/events"),
				}).Return(&awssqs.ListQueueTagsOutput{Tags: map[string]string{"team": "platform"}}, nil)
			},
			then: func(t *testing.T, queues []domain.Queue, err error) {
				require.NoError(t, err)
				require.Len(t, queues, 2)
				assert.Equal(t, "orders", queues[0].Name)
				assert.Equal(t, "payments", queues[0].Team)
				assert.Equal(t, "events", queues[1].Name)
				assert.Equal(t, "platform", queues[1].Team)
			},
		},
		{
			name: "given a ListQueues error, when listing, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("ListQueues", mock.Anything, &awssqs.ListQueuesInput{}).Return(
					nil, errors.New("service unavailable"),
				)
			},
			then: func(t *testing.T, queues []domain.Queue, err error) {
				require.Error(t, err)
				assert.Nil(t, queues)
			},
		},
		{
			name: "given a ListQueueTags error during listing, when listing, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerqueue.MockSQSClient) {
				client.On("ListQueues", mock.Anything, &awssqs.ListQueuesInput{}).Return(
					&awssqs.ListQueuesOutput{
						QueueUrls: []string{"https://sqs.us-east-1.amazonaws.com/123/orders"},
					}, nil,
				)
				client.On("ListQueueTags", mock.Anything, &awssqs.ListQueueTagsInput{
					QueueUrl: aws.String("https://sqs.us-east-1.amazonaws.com/123/orders"),
				}).Return(nil, errors.New("tags unavailable"))
			},
			then: func(t *testing.T, queues []domain.Queue, err error) {
				require.Error(t, err)
				assert.Nil(t, queues)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			client := mockprovisionerqueue.NewMockSQSClient(t)
			repo := queue.New(client)

			// given
			tc.given(t, client)

			// when
			queues, err := repo.List(context.Background())

			// then
			tc.then(t, queues, err)
			client.AssertExpectations(t)
		})
	}
}
