package application

import (
	"bytes"
	"context"
	"fmt"
	"io"
	"net/http"
	"path/filepath"
	"strings"

	"github.com/brothers-it/ticket-platform/api/internal/domain"
	"github.com/brothers-it/ticket-platform/api/internal/infrastructure/storage"
	"github.com/brothers-it/ticket-platform/api/pkg/config"
	"github.com/google/uuid"
)

const (
	// MaxUploadFileSize is 5 MB
	MaxUploadFileSize = 5 * 1024 * 1024
)

// AllowedCategories defines valid folder destinations.
var AllowedCategories = map[string]bool{
	"events":  true,
	"avatars": true,
	"general": true,
}

// AllowedMimeTypes defines permitted image types.
var AllowedMimeTypes = map[string]string{
	"image/jpeg": ".jpg",
	"image/png":  ".png",
	"image/webp": ".webp",
}

// UploadImageInput carries the raw upload stream and metadata.
type UploadImageInput struct {
	Category string
	Filename string
	Size     int64
	Reader   io.Reader
}

// UploadUseCase handles media verification and object persistence.
type UploadUseCase interface {
	UploadImage(ctx context.Context, in UploadImageInput) (*storage.UploadOutput, error)
}

type uploadUseCase struct {
	storage storage.Service
	cfg     config.StorageConfig
}

// NewUploadUseCase instantiates the media upload use case.
func NewUploadUseCase(storageService storage.Service, cfg config.StorageConfig) UploadUseCase {
	return &uploadUseCase{
		storage: storageService,
		cfg:     cfg,
	}
}

func (u *uploadUseCase) UploadImage(ctx context.Context, in UploadImageInput) (*storage.UploadOutput, error) {
	if in.Size <= 0 {
		return nil, domain.NewBadRequest("uploaded file is empty")
	}

	if in.Size > MaxUploadFileSize {
		return nil, domain.NewBadRequest(fmt.Sprintf("file size exceeds maximum allowed limit of %d MB", MaxUploadFileSize/(1024*1024)))
	}

	category := strings.ToLower(strings.TrimSpace(in.Category))
	if category == "" {
		category = "events"
	}

	if !AllowedCategories[category] {
		return nil, domain.NewBadRequest(fmt.Sprintf("invalid category '%s', must be one of: events, avatars, general", category))
	}

	// Read first 512 bytes for MIME type detection
	headerBuf := make([]byte, 512)
	n, err := io.ReadFull(in.Reader, headerBuf)
	if err != nil && err != io.EOF && err != io.ErrUnexpectedEOF {
		return nil, domain.NewBadRequest("failed to read file header for type detection")
	}

	detectedMime := http.DetectContentType(headerBuf[:n])
	ext, allowed := AllowedMimeTypes[detectedMime]
	if !allowed {
		return nil, domain.NewBadRequest(fmt.Sprintf("unsupported media type '%s', only JPEG, PNG, and WebP images are allowed", detectedMime))
	}

	// If the original filename has a valid extension matching the mime, keep it, otherwise use canonical ext
	origExt := strings.ToLower(filepath.Ext(in.Filename))
	if origExt == ".jpeg" || origExt == ".jpg" || origExt == ".png" || origExt == ".webp" {
		ext = origExt
	}

	fileUUID := uuid.New().String()
	key := fmt.Sprintf("%s/%s%s", category, fileUUID, ext)

	// Combine sniffed header and remaining reader
	fullReader := io.MultiReader(bytes.NewReader(headerBuf[:n]), in.Reader)

	out, err := u.storage.Upload(ctx, storage.UploadInput{
		Bucket:      u.cfg.Bucket,
		Key:         key,
		ContentType: detectedMime,
		Size:        in.Size,
		Reader:      fullReader,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to upload image to storage: %w", err)
	}

	return out, nil
}
