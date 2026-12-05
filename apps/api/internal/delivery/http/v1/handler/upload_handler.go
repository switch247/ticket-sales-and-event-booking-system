package handler

import (
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/application"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/response"
	"github.com/switch247/ticket-sales-and-event-booking-system/api/internal/delivery/http/v1/dto"
	"github.com/gin-gonic/gin"
)

// UploadHandler manages multipart file upload endpoints.
type UploadHandler struct {
	uploadUC application.UploadUseCase
}

// NewUploadHandler creates a new UploadHandler.
func NewUploadHandler(uploadUC application.UploadUseCase) *UploadHandler {
	return &UploadHandler{uploadUC: uploadUC}
}

// Upload handles generalized media file uploads.
// @Summary Upload media asset
// @Description Upload an image (JPEG, PNG, WebP <= 5MB) to MinIO S3 storage under a specified category
// @Tags Media Uploads
// @Security BearerAuth
// @Accept multipart/form-data
// @Produce json
// @Param file formData file true "Binary image file (JPEG, PNG, WebP)"
// @Param category formData string false "Destination category: events (default), avatars, general"
// @Success 201 {object} response.Envelope{data=dto.UploadResponse} "Media asset uploaded"
// @Failure 400 {object} response.Envelope{error=response.ErrorPayload} "Validation error (invalid mime, size > 5MB, etc)"
// @Failure 401 {object} response.Envelope{error=response.ErrorPayload} "Unauthorized"
// @Failure 429 {object} response.Envelope{error=response.ErrorPayload} "Rate limit exceeded"
// @Router /uploads [post]
func (h *UploadHandler) Upload(c *gin.Context) {
	fileHeader, err := c.FormFile("file")
	if err != nil {
		response.BadRequest(c, "MISSING_FILE", "file form field is required", nil)
		return
	}

	file, err := fileHeader.Open()
	if err != nil {
		response.BadRequest(c, "INVALID_FILE", "unable to read uploaded file stream", nil)
		return
	}
	defer file.Close()

	category := c.PostForm("category")
	if category == "" {
		category = c.PostForm("folder")
	}

	out, err := h.uploadUC.UploadImage(c.Request.Context(), application.UploadImageInput{
		Category: category,
		Filename: fileHeader.Filename,
		Size:     fileHeader.Size,
		Reader:   file,
	})
	if err != nil {
		response.HandleError(c, err)
		return
	}

	response.Created(c, dto.UploadResponse{
		URL:      out.URL,
		Key:      out.Key,
		Bucket:   out.Bucket,
		MimeType: out.ContentType,
		Size:     out.Size,
	})
}
