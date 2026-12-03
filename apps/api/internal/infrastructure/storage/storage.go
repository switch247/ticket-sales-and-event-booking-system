package storage

import (
	"context"
	"io"
)

// UploadInput represents the binary payload and metadata for an object upload.
type UploadInput struct {
	Bucket      string
	Key         string
	ContentType string
	Size        int64
	Reader      io.Reader
}

// UploadOutput contains details and public URL of an uploaded object.
type UploadOutput struct {
	URL         string `json:"url"`
	Key         string `json:"key"`
	Bucket      string `json:"bucket"`
	ContentType string `json:"mime_type"`
	Size        int64  `json:"size"`
}

// Service defines the storage operations abstraction (S3/MinIO/mock).
type Service interface {
	Upload(ctx context.Context, in UploadInput) (*UploadOutput, error)
	Delete(ctx context.Context, bucket, key string) error
	GetURL(bucket, key string) string
}
