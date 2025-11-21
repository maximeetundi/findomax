package handlers

import (
	"fmt"
	"net/http"
	"path/filepath"
	"time"

	"findomax/backend/internal/services"

	"github.com/gin-gonic/gin"
	"github.com/google/uuid"
)

type UploadHandler struct {
	minioService *services.MinIOService
}

func NewUploadHandler(minioService *services.MinIOService) *UploadHandler {
	return &UploadHandler{
		minioService: minioService,
	}
}

// PresignRequest represents presigned URL request payload
type PresignRequest struct {
	Filename    string `json:"filename" binding:"required"`
	ContentType string `json:"content_type" binding:"required"`
	Folder      string `json:"folder"` // "images" or "documents"
}

// PresignUpload generates a presigned URL for uploading to MinIO
func (h *UploadHandler) PresignUpload(c *gin.Context) {
	var req PresignRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	// Validate content type
	allowedTypes := map[string]bool{
		"image/jpeg":      true,
		"image/png":       true,
		"image/gif":       true,
		"image/webp":      true,
		"application/pdf": true,
	}
	if !allowedTypes[req.ContentType] {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Unsupported file type"})
		return
	}

	// Determine folder
	folder := req.Folder
	if folder == "" {
		if req.ContentType[:5] == "image" {
			folder = "images"
		} else {
			folder = "documents"
		}
	}

	// Generate unique filename
	ext := filepath.Ext(req.Filename)
	uniqueFilename := fmt.Sprintf("%s/%s-%s%s",
		folder,
		time.Now().Format("2006/01/02"),
		uuid.New().String(),
		ext,
	)

	// Generate presigned URL (15 minutes validity)
	presignedURL, err := h.minioService.PresignedUploadURL(uniqueFilename, 15)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to generate presigned URL"})
		return
	}

	// Generate public URL for later retrieval
	publicURL := h.minioService.GetPublicURL(uniqueFilename)

	c.JSON(http.StatusOK, gin.H{
		"upload_url": presignedURL,
		"file_url":   publicURL,
		"filename":   uniqueFilename,
		"expires_in": 900, // seconds
	})
}
