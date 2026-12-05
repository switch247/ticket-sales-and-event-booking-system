package application_test

import (
	"bytes"
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/storage"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/pkg/config"
)

type mockStorageService struct {
	uploadFunc func(ctx context.Context, in storage.UploadInput) (*storage.UploadOutput, error)
}

func (m *mockStorageService) Upload(ctx context.Context, in storage.UploadInput) (*storage.UploadOutput, error) {
	if m.uploadFunc != nil {
		return m.uploadFunc(ctx, in)
	}
	return &storage.UploadOutput{
		URL:         "http://localhost:9000/" + in.Bucket + "/" + in.Key,
		Key:         in.Key,
		Bucket:      in.Bucket,
		ContentType: in.ContentType,
		Size:        in.Size,
	}, nil
}

func (m *mockStorageService) Delete(ctx context.Context, bucket, key string) error {
	return nil
}

func (m *mockStorageService) GetURL(bucket, key string) string {
	return "http://localhost:9000/" + bucket + "/" + key
}

// 1x1 transparent PNG magic bytes
var validPNGBytes = []byte{
	0x89, 0x50, 0x4e, 0x47, 0x0d, 0x0a, 0x1a, 0x0a,
	0x00, 0x00, 0x00, 0x0d, 0x49, 0x48, 0x44, 0x52,
	0x00, 0x00, 0x00, 0x01, 0x00, 0x00, 0x00, 0x01,
	0x08, 0x06, 0x00, 0x00, 0x00, 0x1f, 0x15, 0xc4,
	0x89, 0x00, 0x00, 0x00, 0x0a, 0x49, 0x44, 0x41,
	0x54, 0x78, 0x9c, 0x63, 0x00, 0x01, 0x00, 0x00,
	0x05, 0x00, 0x01, 0x0d, 0x0a, 0x2d, 0xb4, 0x00,
	0x00, 0x00, 0x00, 0x49, 0x45, 0x4e, 0x44, 0xae,
	0x42, 0x60, 0x82,
}

// Minimal JPEG magic bytes (FF D8 FF)
var validJPEGBytes = []byte{0xFF, 0xD8, 0xFF, 0xE0, 0x00, 0x10, 0x4A, 0x46, 0x49, 0x46, 0x00, 0x01}

func TestUploadUseCase_UploadImage(t *testing.T) {
	cfg := config.StorageConfig{
		Bucket:    "ticketflow-images",
		PublicURL: "http://localhost:9000",
	}

	t.Run("success_png_upload", func(t *testing.T) {
		mockStorage := &mockStorageService{}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		out, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "events",
			Filename: "interior.png",
			Size:     int64(len(validPNGBytes)),
			Reader:   bytes.NewReader(validPNGBytes),
		})

		require.NoError(t, err)
		assert.Equal(t, "ticketflow-images", out.Bucket)
		assert.Equal(t, "image/png", out.ContentType)
		assert.True(t, strings.HasPrefix(out.Key, "events/"))
		assert.True(t, strings.HasSuffix(out.Key, ".png"))
		assert.Contains(t, out.URL, "http://localhost:9000/ticketflow-images/events/")
	})

	t.Run("success_jpeg_upload_defaults_to_events_category", func(t *testing.T) {
		mockStorage := &mockStorageService{}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		out, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "", // should default to "events"
			Filename: "pizza.jpg",
			Size:     int64(len(validJPEGBytes)),
			Reader:   bytes.NewReader(validJPEGBytes),
		})

		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(out.Key, "events/"))
		assert.Equal(t, "image/jpeg", out.ContentType)
	})

	t.Run("success_avatar_category", func(t *testing.T) {
		mockStorage := &mockStorageService{}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		out, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "avatars",
			Filename: "profile.png",
			Size:     int64(len(validPNGBytes)),
			Reader:   bytes.NewReader(validPNGBytes),
		})

		require.NoError(t, err)
		assert.True(t, strings.HasPrefix(out.Key, "avatars/"))
	})

	t.Run("empty_file_rejected", func(t *testing.T) {
		mockStorage := &mockStorageService{}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		_, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "events",
			Filename: "empty.jpg",
			Size:     0,
			Reader:   bytes.NewReader([]byte{}),
		})

		require.Error(t, err)
		assert.True(t, errors.Is(err, domain.ErrValidation))
		assert.Contains(t, err.Error(), "empty")
	})

	t.Run("oversized_file_rejected", func(t *testing.T) {
		mockStorage := &mockStorageService{}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		_, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "events",
			Filename: "huge.jpg",
			Size:     6 * 1024 * 1024, // 6 MB exceeds 5 MB limit
			Reader:   bytes.NewReader(validJPEGBytes),
		})

		require.Error(t, err)
		assert.True(t, errors.Is(err, domain.ErrValidation))
		assert.Contains(t, err.Error(), "exceeds maximum allowed limit")
	})

	t.Run("invalid_category_rejected", func(t *testing.T) {
		mockStorage := &mockStorageService{}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		_, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "../../../etc",
			Filename: "exploit.png",
			Size:     int64(len(validPNGBytes)),
			Reader:   bytes.NewReader(validPNGBytes),
		})

		require.Error(t, err)
		assert.True(t, errors.Is(err, domain.ErrValidation))
		assert.Contains(t, err.Error(), "invalid category")
	})

	t.Run("unsupported_media_type_rejected", func(t *testing.T) {
		mockStorage := &mockStorageService{}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		textPayload := []byte("<html><script>alert('xss')</script></html>")
		_, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "events",
			Filename: "bad.html",
			Size:     int64(len(textPayload)),
			Reader:   bytes.NewReader(textPayload),
		})

		require.Error(t, err)
		assert.True(t, errors.Is(err, domain.ErrValidation))
		assert.Contains(t, err.Error(), "unsupported media type")
	})

	t.Run("storage_upload_error", func(t *testing.T) {
		mockStorage := &mockStorageService{
			uploadFunc: func(ctx context.Context, in storage.UploadInput) (*storage.UploadOutput, error) {
				return nil, errors.New("s3 connection failed")
			},
		}
		uc := application.NewUploadUseCase(mockStorage, cfg)

		_, err := uc.UploadImage(context.Background(), application.UploadImageInput{
			Category: "events",
			Filename: "pic.png",
			Size:     int64(len(validPNGBytes)),
			Reader:   bytes.NewReader(validPNGBytes),
		})
		require.Error(t, err)
		assert.Contains(t, err.Error(), "s3 connection failed")
	})
}
