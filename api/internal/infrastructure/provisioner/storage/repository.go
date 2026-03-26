package storage

import (
	"context"
	"errors"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	smithy "github.com/aws/smithy-go"
	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
)

// Provisioner implements domain/storage.Repository using AWS S3.
type Provisioner struct {
	client S3Client
}

func New(client S3Client) domain.Repository {
	return &Provisioner{client: client}
}

func (p *Provisioner) Exists(ctx context.Context, name, team string) (bool, error) {
	_, err := p.client.HeadBucket(ctx, &awss3.HeadBucketInput{
		Bucket: aws.String(name),
	})
	if err != nil {
		var notFound *types.NotFound
		if errors.As(err, &notFound) {
			return false, nil
		}
		return false, err
	}

	tagsOut, err := p.client.GetBucketTagging(ctx, &awss3.GetBucketTaggingInput{
		Bucket: aws.String(name),
	})
	if err != nil {
		return false, err
	}

	for _, tag := range tagsOut.TagSet {
		if aws.ToString(tag.Key) == "team" && aws.ToString(tag.Value) == team {
			return true, nil
		}
	}

	return false, nil
}

func (p *Provisioner) Create(ctx context.Context, bucket domain.Bucket) error {
	_, err := p.client.CreateBucket(ctx, &awss3.CreateBucketInput{
		Bucket: aws.String(bucket.Name),
	})
	if err != nil {
		return err
	}

	if bucket.Team != "" {
		_, err = p.client.PutBucketTagging(ctx, &awss3.PutBucketTaggingInput{
			Bucket: aws.String(bucket.Name),
			Tagging: &types.Tagging{
				TagSet: []types.Tag{
					{Key: aws.String("team"), Value: aws.String(bucket.Team)},
				},
			},
		})
	}

	return err
}

func (p *Provisioner) Delete(ctx context.Context, name string) error {
	_, err := p.client.DeleteBucket(ctx, &awss3.DeleteBucketInput{
		Bucket: aws.String(name),
	})
	return err
}

func (p *Provisioner) List(ctx context.Context) ([]domain.Bucket, error) {
	out, err := p.client.ListBuckets(ctx, &awss3.ListBucketsInput{})
	if err != nil {
		return nil, err
	}

	buckets := make([]domain.Bucket, 0, len(out.Buckets))
	for _, b := range out.Buckets {
		name := aws.ToString(b.Name)

		tagsOut, err := p.client.GetBucketTagging(ctx, &awss3.GetBucketTaggingInput{
			Bucket: aws.String(name),
		})
		if err != nil {
			var apiErr smithy.APIError
			if errors.As(err, &apiErr) && apiErr.ErrorCode() == "NoSuchTagSet" {
				buckets = append(buckets, domain.Bucket{Name: name, Team: ""})
				continue
			}
			return nil, err
		}

		team := ""
		for _, tag := range tagsOut.TagSet {
			if aws.ToString(tag.Key) == "team" {
				team = aws.ToString(tag.Value)
				break
			}
		}
		buckets = append(buckets, domain.Bucket{Name: name, Team: team})
	}

	return buckets, nil
}
