package dto

// UploadResponse represents the response payload for a media upload.
type UploadResponse struct {
	URL      string `json:"url"`
	Key      string `json:"key"`
	Bucket   string `json:"bucket"`
	MimeType string `json:"mime_type"`
	Size     int64  `json:"size"`
}
