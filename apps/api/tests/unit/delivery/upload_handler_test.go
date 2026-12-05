package delivery_test

import (
	"bytes"
	"context"
	"mime/multipart"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/handler"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/domain"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/infrastructure/storage"
	"github.com/gin-gonic/gin"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"
)

type MockUploadUseCase struct {
	mock.Mock
}

func (m *MockUploadUseCase) UploadImage(ctx context.Context, in application.UploadImageInput) (*storage.UploadOutput, error) {
	args := m.Called(ctx, in.Category, in.Filename)
	if args.Get(0) == nil {
		return nil, args.Error(1)
	}
	return args.Get(0).(*storage.UploadOutput), args.Error(1)
}

func TestUploadHandler_Upload(t *testing.T) {
	mockUC := new(MockUploadUseCase)
	h := handler.NewUploadHandler(mockUC)

	r := gin.New()
	r.POST("/uploads", h.Upload)

	t.Run("success_multipart_upload", func(t *testing.T) {
		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("file", "test.png")
		part.Write([]byte("fake-png-content"))
		writer.WriteField("category", "avatars")
		writer.Close()

		mockUC.On("UploadImage", mock.Anything, "avatars", "test.png").Return(&storage.UploadOutput{
			URL:         "http://cdn.local/avatars/test.png",
			Key:         "avatars/test.png",
			Bucket:      "media",
			ContentType: "image/png",
			Size:        16,
		}, nil)

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/uploads", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusCreated, w.Code)
		assert.Contains(t, w.Body.String(), "http://cdn.local/avatars/test.png")
	})

	t.Run("missing_file_field_returns_400", func(t *testing.T) {
		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)
		writer.WriteField("category", "avatars")
		writer.Close()

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/uploads", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
		assert.Contains(t, w.Body.String(), "MISSING_FILE")
	})

	t.Run("usecase_validation_error_returns_400", func(t *testing.T) {
		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("file", "bad.exe")
		part.Write([]byte("bad"))
		writer.Close()

		mockUC.On("UploadImage", mock.Anything, "", "bad.exe").Return(nil, domain.NewBadRequest("unsupported media type"))

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/uploads", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusBadRequest, w.Code)
	})

	t.Run("upload_with_folder_fallback_and_internal_err", func(t *testing.T) {
		body := new(bytes.Buffer)
		writer := multipart.NewWriter(body)
		part, _ := writer.CreateFormFile("file", "image.png")
		part.Write([]byte("fake-png-bytes"))
		writer.WriteField("folder", "events")
		writer.Close()

		mockUC.On("UploadImage", mock.Anything, "events", "image.png").Return(nil, domain.ErrInternal).Once()

		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/uploads", body)
		req.Header.Set("Content-Type", writer.FormDataContentType())
		r.ServeHTTP(w, req)

		assert.Equal(t, http.StatusInternalServerError, w.Code)
	})

	t.Run("upload_invalid_multipart_body_error", func(t *testing.T) {
		w := httptest.NewRecorder()
		req, _ := http.NewRequest(http.MethodPost, "/uploads", bytes.NewBufferString("not-multipart"))
		req.Header.Set("Content-Type", "multipart/form-data; boundary=invalid-boundary")
		r.ServeHTTP(w, req)
		assert.Equal(t, http.StatusBadRequest, w.Code)
	})
}
