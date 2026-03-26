package queue

import (
	"context"
	"errors"
	"fmt"
	"strings"

	"github.com/aws/aws-sdk-go-v2/aws"
	awssqs "github.com/aws/aws-sdk-go-v2/service/sqs"
	"github.com/aws/aws-sdk-go-v2/service/sqs/types"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/queue"
)

// Provisioner implements domain/queue.Repository using AWS SQS.
type Provisioner struct {
	client SQSClient
}

func New(client SQSClient) domain.Repository {
	return &Provisioner{client: client}
}

func (p *Provisioner) Exists(ctx context.Context, name, team string) (bool, error) {
	urlOut, err := p.client.GetQueueUrl(ctx, &awssqs.GetQueueUrlInput{
		QueueName: aws.String(name),
	})
	if err != nil {
		var notFound *types.QueueDoesNotExist
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}

	tagsOut, err := p.client.ListQueueTags(ctx, &awssqs.ListQueueTagsInput{
		QueueUrl: urlOut.QueueUrl,
	})
	if err != nil {
		return false, err
	}

	return tagsOut.Tags["team"] == team, nil
}

func (p *Provisioner) Create(ctx context.Context, queue domain.Queue) error {
	input := &awssqs.CreateQueueInput{
		QueueName:  aws.String(queue.Name),
		Attributes: map[string]string{},
	}

	if queue.IsFIFO {
		input.Attributes["FifoQueue"] = "true"
	}

	if queue.DLQName != "" {
		dlqARN, err := p.getQueueARN(ctx, queue.DLQName)
		if err != nil {
			return fmt.Errorf("failed to resolve DLQ %q: %w", queue.DLQName, err)
		}
		input.Attributes["RedrivePolicy"] = fmt.Sprintf(
			`{"maxReceiveCount":"3","deadLetterTargetArn":"%s"}`, dlqARN,
		)
	}

	if queue.Team != "" {
		input.Tags = map[string]string{"team": queue.Team}
	}

	_, err := p.client.CreateQueue(ctx, input)
	return err
}

func (p *Provisioner) Delete(ctx context.Context, name string) error {
	urlOut, err := p.client.GetQueueUrl(ctx, &awssqs.GetQueueUrlInput{
		QueueName: aws.String(name),
	})
	if err != nil {
		return fmt.Errorf("failed to get queue URL for %q: %w", name, err)
	}

	_, err = p.client.DeleteQueue(ctx, &awssqs.DeleteQueueInput{
		QueueUrl: urlOut.QueueUrl,
	})
	return err
}

func (p *Provisioner) List(ctx context.Context) ([]domain.Queue, error) {
	out, err := p.client.ListQueues(ctx, &awssqs.ListQueuesInput{})
	if err != nil {
		return nil, err
	}

	queues := make([]domain.Queue, 0, len(out.QueueUrls))
	for _, url := range out.QueueUrls {
		// URL format: https://sqs.region.amazonaws.com/account-id/queue-name
		parts := strings.Split(url, "/")
		name := parts[len(parts)-1]

		tagsOut, err := p.client.ListQueueTags(ctx, &awssqs.ListQueueTagsInput{
			QueueUrl: aws.String(url),
		})
		if err != nil {
			return nil, err
		}

		team := tagsOut.Tags["team"]
		queues = append(queues, domain.Queue{Name: name, Team: team})
	}

	return queues, nil
}

func (p *Provisioner) getQueueARN(ctx context.Context, name string) (string, error) {
	urlOut, err := p.client.GetQueueUrl(ctx, &awssqs.GetQueueUrlInput{
		QueueName: aws.String(name),
	})
	if err != nil {
		return "", err
	}

	attrOut, err := p.client.GetQueueAttributes(ctx, &awssqs.GetQueueAttributesInput{
		QueueUrl:       urlOut.QueueUrl,
		AttributeNames: []types.QueueAttributeName{types.QueueAttributeNameQueueArn},
	})
	if err != nil {
		return "", err
	}

	return attrOut.Attributes[string(types.QueueAttributeNameQueueArn)], nil
}
