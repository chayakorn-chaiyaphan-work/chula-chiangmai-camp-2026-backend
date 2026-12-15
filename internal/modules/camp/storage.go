package camp

import (
	"bytes"
	"context"
	"errors"
	"io"
	"time"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/service/s3"
)

type EvidenceStore interface {
	Put(context.Context, string, string, []byte) error
	Get(context.Context, string) ([]byte, error)
	Delete(context.Context, string) error
}

type bucketStore struct {
	client *s3.Client
	bucket string
}

func NewS3(ctx context.Context, bucket, region string) (EvidenceStore, error) {
	if bucket == "" || region == "" {
		return nil, errors.New("EVIDENCE_BUCKET and AWS_REGION required")
	}
	cfg, err := config.LoadDefaultConfig(ctx, config.WithRegion(region))
	if err != nil {
		return nil, err
	}
	if _, err = cfg.Credentials.Retrieve(ctx); err != nil {
		return nil, err
	}
	return &bucketStore{s3.NewFromConfig(cfg), bucket}, nil
}
func (b *bucketStore) Put(ctx context.Context, key, mime string, data []byte) error {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	_, err := b.client.PutObject(ctx, &s3.PutObjectInput{Bucket: &b.bucket, Key: &key, ContentType: &mime, Body: bytes.NewReader(data), CacheControl: aws.String("private, no-store")})
	return err
}
func (b *bucketStore) Get(ctx context.Context, key string) ([]byte, error) {
	ctx, cancel := context.WithTimeout(ctx, 20*time.Second)
	defer cancel()
	out, err := b.client.GetObject(ctx, &s3.GetObjectInput{Bucket: &b.bucket, Key: &key})
	if err != nil {
		return nil, err
	}
	defer out.Body.Close()
	data, err := io.ReadAll(io.LimitReader(out.Body, (10<<20)+1))
	if len(data) > 10<<20 {
		return nil, errors.New("oversized evidence object")
	}
	return data, err
}
func (b *bucketStore) Delete(ctx context.Context, key string) error {
	_, err := b.client.DeleteObject(ctx, &s3.DeleteObjectInput{Bucket: &b.bucket, Key: &key})
	return err
}
