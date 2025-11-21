package services

import (
	"context"
	"fmt"
	"log"
	"time"

	"findomax/backend/internal/config"

	"github.com/minio/minio-go/v7"
	"github.com/minio/minio-go/v7/pkg/credentials"
)

// MinIOService handles MinIO storage operations
type MinIOService struct {
	client *minio.Client
	bucket string
}

// NewMinIOService creates a new MinIO service instance
func NewMinIOService(cfg *config.MinIOConfig) (*MinIOService, error) {
	// Initialize MinIO client
	client, err := minio.New(cfg.Endpoint, &minio.Options{
		Creds:  credentials.NewStaticV4(cfg.AccessKey, cfg.SecretKey, ""),
		Secure: cfg.UseSSL,
		Region: cfg.Region,
	})
	if err != nil {
		return nil, fmt.Errorf("failed to create MinIO client: %w", err)
	}

	service := &MinIOService{
		client: client,
		bucket: cfg.Bucket,
	}

	// Ensure bucket exists
	if err := service.ensureBucket(); err != nil {
		return nil, err
	}

	log.Printf("✓ MinIO service initialized (bucket: %s)", cfg.Bucket)
	return service, nil
}

// ensureBucket creates the bucket if it doesn't exist
func (s *MinIOService) ensureBucket() error {
	ctx := context.Background()
	
	exists, err := s.client.BucketExists(ctx, s.bucket)
	if err != nil {
		return fmt.Errorf("failed to check bucket existence: %w", err)
	}

	if !exists {
		err = s.client.MakeBucket(ctx, s.bucket, minio.MakeBucketOptions{})
		if err != nil {
			return fmt.Errorf("failed to create bucket: %w", err)
		}
		log.Printf("✓ Created MinIO bucket: %s", s.bucket)
		
		// Set bucket policy to allow public read for images
		policy := fmt.Sprintf(`{
			"Version": "2012-10-17",
			"Statement": [
				{
					"Effect": "Allow",
					"Principal": {"AWS": ["*"]},
					"Action": ["s3:GetObject"],
					"Resource": ["arn:aws:s3:::%s/images/*"]
				}
			]
		}`, s.bucket)
		
		err = s.client.SetBucketPolicy(ctx, s.bucket, policy)
		if err != nil {
			log.Printf("Warning: failed to set bucket policy: %v", err)
		}
	}

	return nil
}

// PresignedUploadURL generates a presigned URL for uploading a file
func (s *MinIOService) PresignedUploadURL(objectName string, expiryMinutes int) (string, error) {
	ctx := context.Background()
	
	expiry := time.Duration(expiryMinutes) * time.Minute
	
	presignedURL, err := s.client.PresignedPutObject(ctx, s.bucket, objectName, expiry)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned upload URL: %w", err)
	}

	return presignedURL.String(), nil
}

// PresignedDownloadURL generates a presigned URL for downloading a file
func (s *MinIOService) PresignedDownloadURL(objectName string, expiryMinutes int) (string, error) {
	ctx := context.Background()
	
	expiry := time.Duration(expiryMinutes) * time.Minute
	
	presignedURL, err := s.client.PresignedGetObject(ctx, s.bucket, objectName, expiry, nil)
	if err != nil {
		return "", fmt.Errorf("failed to generate presigned download URL: %w", err)
	}

	return presignedURL.String(), nil
}

// GetPublicURL returns the public URL for an object (if bucket is public)
func (s *MinIOService) GetPublicURL(objectName string) string {
	// For development with MinIO
	endpoint := s.client.EndpointURL().String()
	return fmt.Sprintf("%s/%s/%s", endpoint, s.bucket, objectName)
}

// DeleteObject deletes an object from MinIO
func (s *MinIOService) DeleteObject(objectName string) error {
	ctx := context.Background()
	
	err := s.client.RemoveObject(ctx, s.bucket, objectName, minio.RemoveObjectOptions{})
	if err != nil {
		return fmt.Errorf("failed to delete object: %w", err)
	}

	return nil
}

// DeleteObjects deletes multiple objects from MinIO
func (s *MinIOService) DeleteObjects(objectNames []string) error {
	ctx := context.Background()
	
	objectsCh := make(chan minio.ObjectInfo)
	
	go func() {
		defer close(objectsCh)
		for _, name := range objectNames {
			objectsCh <- minio.ObjectInfo{Key: name}
		}
	}()
	
	errorCh := s.client.RemoveObjects(ctx, s.bucket, objectsCh, minio.RemoveObjectsOptions{})
	
	for err := range errorCh {
		if err.Err != nil {
			return fmt.Errorf("failed to delete object %s: %w", err.ObjectName, err.Err)
		}
	}

	return nil
}
