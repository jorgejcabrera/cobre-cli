package storage_test

import (
	"context"
	"errors"
	"testing"

	"github.com/aws/aws-sdk-go-v2/aws"
	awss3 "github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/aws/aws-sdk-go-v2/service/s3/types"
	smithy "github.com/aws/smithy-go"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
	"github.com/stretchr/testify/require"

	domain "github.com/jorgecabrera/cobre-cli/api/internal/domain/storage"
	"github.com/jorgecabrera/cobre-cli/api/internal/infrastructure/provisioner/storage"
	mockprovisionerstorage "github.com/jorgecabrera/cobre-cli/api/mocks/provisioner/storage"
)

func TestExists(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, client *mockprovisionerstorage.MockS3Client)
		then  func(t *testing.T, exists bool, err error)
	}{
		{
			name: "given a bucket that does not exist, when checking existence, then it must return false",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("HeadBucket", mock.Anything, &awss3.HeadBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(nil, &types.NotFound{})
			},
			then: func(t *testing.T, exists bool, err error) {
				require.NoError(t, err)
				assert.False(t, exists)
			},
		},
		{
			name: "given an unexpected HeadBucket error, when checking existence, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("HeadBucket", mock.Anything, &awss3.HeadBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(nil, errors.New("connection refused"))
			},
			then: func(t *testing.T, exists bool, err error) {
				require.Error(t, err)
			},
		},
		{
			name: "given a bucket that exists with a matching team tag, when checking existence, then it must return true",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("HeadBucket", mock.Anything, &awss3.HeadBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.HeadBucketOutput{}, nil)
				client.On("GetBucketTagging", mock.Anything, &awss3.GetBucketTaggingInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.GetBucketTaggingOutput{
					TagSet: []types.Tag{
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
			name: "given a bucket that exists with a different team tag, when checking existence, then it must return false",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("HeadBucket", mock.Anything, &awss3.HeadBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.HeadBucketOutput{}, nil)
				client.On("GetBucketTagging", mock.Anything, &awss3.GetBucketTaggingInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.GetBucketTaggingOutput{
					TagSet: []types.Tag{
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
			name: "given a GetBucketTagging error, when checking existence, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("HeadBucket", mock.Anything, &awss3.HeadBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.HeadBucketOutput{}, nil)
				client.On("GetBucketTagging", mock.Anything, &awss3.GetBucketTaggingInput{
					Bucket: aws.String("my-bucket"),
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
			client := mockprovisionerstorage.NewMockS3Client(t)
			repo := storage.New(client)

			// given
			tc.given(t, client)

			// when
			exists, err := repo.Exists(context.Background(), "my-bucket", "platform")

			// then
			tc.then(t, exists, err)
			client.AssertExpectations(t)
		})
	}
}

func TestCreate(t *testing.T) {
	testCases := []struct {
		name  string
		input domain.Bucket
		given func(t *testing.T, client *mockprovisionerstorage.MockS3Client)
		then  func(t *testing.T, err error)
	}{
		{
			name:  "given a bucket without a team, when creating, then it must succeed",
			input: domain.Bucket{Name: "my-bucket"},
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("CreateBucket", mock.Anything, &awss3.CreateBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.CreateBucketOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a bucket with a team tag, when creating, then it must tag the bucket",
			input: domain.Bucket{Name: "my-bucket", Team: "platform"},
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("CreateBucket", mock.Anything, &awss3.CreateBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.CreateBucketOutput{}, nil)
				client.On("PutBucketTagging", mock.Anything, &awss3.PutBucketTaggingInput{
					Bucket: aws.String("my-bucket"),
					Tagging: &types.Tagging{
						TagSet: []types.Tag{
							{Key: aws.String("team"), Value: aws.String("platform")},
						},
					},
				}).Return(&awss3.PutBucketTaggingOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name:  "given a CreateBucket error, when creating, then it must propagate the error",
			input: domain.Bucket{Name: "my-bucket"},
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("CreateBucket", mock.Anything, &awss3.CreateBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(nil, errors.New("bucket already exists"))
			},
			then: func(t *testing.T, err error) {
				require.Error(t, err)
			},
		},
		{
			name:  "given a PutBucketTagging error, when creating, then it must propagate the error",
			input: domain.Bucket{Name: "my-bucket", Team: "platform"},
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("CreateBucket", mock.Anything, &awss3.CreateBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.CreateBucketOutput{}, nil)
				client.On("PutBucketTagging", mock.Anything, &awss3.PutBucketTaggingInput{
					Bucket: aws.String("my-bucket"),
					Tagging: &types.Tagging{
						TagSet: []types.Tag{
							{Key: aws.String("team"), Value: aws.String("platform")},
						},
					},
				}).Return(nil, errors.New("tagging failed"))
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
			client := mockprovisionerstorage.NewMockS3Client(t)
			repo := storage.New(client)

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
		given func(t *testing.T, client *mockprovisionerstorage.MockS3Client)
		then  func(t *testing.T, err error)
	}{
		{
			name: "given an existing bucket, when deleting, then it must succeed",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("DeleteBucket", mock.Anything, &awss3.DeleteBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(&awss3.DeleteBucketOutput{}, nil)
			},
			then: func(t *testing.T, err error) {
				require.NoError(t, err)
			},
		},
		{
			name: "given a DeleteBucket error, when deleting, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("DeleteBucket", mock.Anything, &awss3.DeleteBucketInput{
					Bucket: aws.String("my-bucket"),
				}).Return(nil, errors.New("bucket not found"))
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
			client := mockprovisionerstorage.NewMockS3Client(t)
			repo := storage.New(client)

			// given
			tc.given(t, client)

			// when
			err := repo.Delete(context.Background(), "my-bucket")

			// then
			tc.then(t, err)
			client.AssertExpectations(t)
		})
	}
}

func TestList(t *testing.T) {
	testCases := []struct {
		name  string
		given func(t *testing.T, client *mockprovisionerstorage.MockS3Client)
		then  func(t *testing.T, buckets []domain.Bucket, err error)
	}{
		{
			name: "given buckets with team tags, when listing, then it must return buckets with name and team",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("ListBuckets", mock.Anything, &awss3.ListBucketsInput{}).Return(
					&awss3.ListBucketsOutput{
						Buckets: []types.Bucket{
							{Name: aws.String("bucket-a")},
							{Name: aws.String("bucket-b")},
						},
					}, nil,
				)
				client.On("GetBucketTagging", mock.Anything, &awss3.GetBucketTaggingInput{
					Bucket: aws.String("bucket-a"),
				}).Return(&awss3.GetBucketTaggingOutput{
					TagSet: []types.Tag{{Key: aws.String("team"), Value: aws.String("media")}},
				}, nil)
				client.On("GetBucketTagging", mock.Anything, &awss3.GetBucketTaggingInput{
					Bucket: aws.String("bucket-b"),
				}).Return(&awss3.GetBucketTaggingOutput{
					TagSet: []types.Tag{{Key: aws.String("team"), Value: aws.String("platform")}},
				}, nil)
			},
			then: func(t *testing.T, buckets []domain.Bucket, err error) {
				require.NoError(t, err)
				require.Len(t, buckets, 2)
				assert.Equal(t, "bucket-a", buckets[0].Name)
				assert.Equal(t, "media", buckets[0].Team)
				assert.Equal(t, "bucket-b", buckets[1].Name)
				assert.Equal(t, "platform", buckets[1].Team)
			},
		},
		{
			name: "given a bucket without tags, when listing, then it must return the bucket with empty team",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("ListBuckets", mock.Anything, &awss3.ListBucketsInput{}).Return(
					&awss3.ListBucketsOutput{
						Buckets: []types.Bucket{{Name: aws.String("no-tag-bucket")}},
					}, nil,
				)
				client.On("GetBucketTagging", mock.Anything, &awss3.GetBucketTaggingInput{
					Bucket: aws.String("no-tag-bucket"),
				}).Return(nil, &smithy.GenericAPIError{Code: "NoSuchTagSet", Message: "The TagSet does not exist"})
			},
			then: func(t *testing.T, buckets []domain.Bucket, err error) {
				require.NoError(t, err)
				require.Len(t, buckets, 1)
				assert.Equal(t, "no-tag-bucket", buckets[0].Name)
				assert.Equal(t, "", buckets[0].Team)
			},
		},
		{
			name: "given a ListBuckets error, when listing, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("ListBuckets", mock.Anything, &awss3.ListBucketsInput{}).Return(
					nil, errors.New("service unavailable"),
				)
			},
			then: func(t *testing.T, buckets []domain.Bucket, err error) {
				require.Error(t, err)
				assert.Nil(t, buckets)
			},
		},
		{
			name: "given a GetBucketTagging error during listing, when listing, then it must propagate the error",
			given: func(t *testing.T, client *mockprovisionerstorage.MockS3Client) {
				client.On("ListBuckets", mock.Anything, &awss3.ListBucketsInput{}).Return(
					&awss3.ListBucketsOutput{
						Buckets: []types.Bucket{{Name: aws.String("my-bucket")}},
					}, nil,
				)
				client.On("GetBucketTagging", mock.Anything, &awss3.GetBucketTaggingInput{
					Bucket: aws.String("my-bucket"),
				}).Return(nil, errors.New("tags unavailable"))
			},
			then: func(t *testing.T, buckets []domain.Bucket, err error) {
				require.Error(t, err)
				assert.Nil(t, buckets)
			},
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			// setup
			client := mockprovisionerstorage.NewMockS3Client(t)
			repo := storage.New(client)

			// given
			tc.given(t, client)

			// when
			buckets, err := repo.List(context.Background())

			// then
			tc.then(t, buckets, err)
			client.AssertExpectations(t)
		})
	}
}
