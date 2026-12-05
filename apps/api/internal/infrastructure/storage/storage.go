package storage

import "github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"

// UploadInput represents the binary payload and metadata for an object upload.
type UploadInput = domain.UploadInput

// UploadOutput contains details and public URL of an uploaded object.
type UploadOutput = domain.UploadOutput

// Service defines the storage operations abstraction (S3/MinIO/mock).
type Service = domain.ObjectStorage
