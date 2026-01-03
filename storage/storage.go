package storage

import (
	"bytes"
	"context"
	"fmt"
	"log"
	"os"

	"github.com/aws/aws-sdk-go-v2/aws"
	"github.com/aws/aws-sdk-go-v2/config"
	"github.com/aws/aws-sdk-go-v2/credentials"
	"github.com/aws/aws-sdk-go-v2/service/s3"
	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/option"
	"github.com/cloudflare/cloudflare-go/v6/r2"
)

type R2Client struct {
	api        *cloudflare.Client // Management API
	s3Client   *s3.Client         // Data Plane API
	accountID  string
	bucketName string
	ctx        context.Context
}

// NewClient initializes a hybrid Cloudflare/S3 client
func NewClient() *R2Client {
	apiToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	bucketName := os.Getenv("CLOUDFLARE_BUCKET_NAME")
	accessKey := os.Getenv("CLOUDFLARE_R2_ACCESS_KEY_ID")
	secretKey := os.Getenv("CLOUDFLARE_R2_SECRET_ACCESS_KEY")

	if apiToken == "" || accountID == "" || bucketName == "" || accessKey == "" || secretKey == "" {
		log.Fatal("All R2 and Cloudflare credentials must be set in environment variables")
	}

	ctx := context.Background()

	// 1. Initialize Management API
	api := cloudflare.NewClient(option.WithAPIToken(apiToken))

	// 2. Initialize S3 Data Client (Modern Pattern)
	cfg, err := config.LoadDefaultConfig(ctx,
		config.WithRegion("auto"),
		config.WithCredentialsProvider(credentials.NewStaticCredentialsProvider(accessKey, secretKey, "")),
	)
	if err != nil {
		log.Fatalf("Unable to load SDK config: %v", err)
	}

	s3Client := s3.NewFromConfig(cfg, func(o *s3.Options) {
		o.BaseEndpoint = aws.String(fmt.Sprintf("https://%s.r2.cloudflarestorage.com", accountID))
	})

	log.Println("Cloudflare R2 Hybrid Client initialized")

	return &R2Client{
		ctx:        ctx,
		api:        api,
		s3Client:   s3Client,
		accountID:  accountID,
		bucketName: bucketName,
	}
}

// --- Management Functions (Cloudflare API) ---

func (c *R2Client) InitializeBucket() error {
	fmt.Println("Getting bucket...")
	bucket, err := c.api.R2.Buckets.Get(c.ctx, c.bucketName, r2.BucketGetParams{
		AccountID: cloudflare.String(c.accountID),
	})

	if err != nil {
		fmt.Println("Bucket not found, creating...")
		params := r2.BucketNewParams{
			Name:      cloudflare.String(c.bucketName),
			AccountID: cloudflare.String(c.accountID),
		}
		_, err := c.api.R2.Buckets.New(c.ctx, params)
		return err
	}

	fmt.Printf("Bucket %s is ready.\n", bucket.Name)
	return nil
}

// --- Data Functions (S3 API) ---

// UploadObject uploads file bytes to the bucket
func (c *R2Client) UploadObject(key string, data []byte, contentType string) error {
	_, err := c.s3Client.PutObject(c.ctx, &s3.PutObjectInput{
		Bucket:      aws.String(c.bucketName),
		Key:         aws.String(key),
		Body:        bytes.NewReader(data),
		ContentType: aws.String(contentType),
	})
	if err != nil {
		return fmt.Errorf("upload failed: %w", err)
	}
	return nil
}

// DeleteObject removes a file from the bucket
func (c *R2Client) DeleteObject(key string) error {
	_, err := c.s3Client.DeleteObject(c.ctx, &s3.DeleteObjectInput{
		Bucket: aws.String(c.bucketName),
		Key:    aws.String(key),
	})
	return err
}

// GetPublicURL returns the URL for a file (Assumes you have a custom domain/worker set up)
func (c *R2Client) GetPublicURL(key string) string {
	domain := os.Getenv("CLOUDFLARE_R2_PUBLIC_DOMAIN") // e.g., "assets.yourdomain.com"
	return fmt.Sprintf("https://%s/%s", domain, key)
}
