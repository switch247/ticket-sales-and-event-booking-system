package storage

import (
	"context"
	"fmt"
	"strings"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

type minioStorage struct {
	client    *minio.Client
	publicURL string
	endpoint  string
	useSSL    bool
}

// NewMinIOStorage creates a new S3/MinIO compatible storage client.
func NewMinIOStorage(cfg config.StorageConfig) (Service, error) {
	endpoint := cfg.Endpoint
	endpoint = strings.TrimPrefix(endpoint, "http://")
	endpoint = strings.TrimPrefix(endpoint, "https://")

	client, err := minio.New(endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to initialize minio client: %w", err)
	}

	publicURL := strings.TrimRight(cfg.PublicURL, "/")
	if publicURL == "" {
		scheme := "http"
		if cfg.UseSSL {
			scheme = "https"
		}
		publicURL = fmt.Sprintf("%s://%s", scheme, endpoint)
	}

	return &minioStorage{
		client:    client,
		publicURL: publicURL,
		endpoint:  endpoint,
		useSSL:    cfg.UseSSL,
	}, nil
}

// Upload uploads an object stream to MinIO/S3.
func (s *minioStorage) Upload(ctx context.Context, in UploadInput) (*UploadOutput, error) {
	opts := minio.PutObjectOptions{
		ContentType: in.ContentType,
	}

	info, err := s.client.PutObject(ctx, in.Bucket, in.Key, in.Reader, in.Size, opts)
	if err != nil {
		return nil, fmt.Errorf("minio put object failed: %w", err)
	}

	return &UploadOutput{
		URL:         fmt.Sprintf("%s/%s/%s", s.publicURL, in.Bucket, in.Key),
		Key:         in.Key,
		Bucket:      in.Bucket,
		ContentType: in.ContentType,
		Size:        info.Size,
	}, nil
}

// Delete removes an object from the specified bucket.
func (s *minioStorage) Delete(ctx context.Context, bucket, key string) error {
	return s.client.RemoveObject(ctx, bucket, key, minio.RemoveObjectOptions{})
}

// GetURL constructs the public URL for an object key.
func (s *minioStorage) GetURL(bucket, key string) string {
	return fmt.Sprintf("%s/%s/%s", s.publicURL, bucket, key)
}
