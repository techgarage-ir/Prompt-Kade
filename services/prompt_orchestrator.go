package services

import (
	"fmt"
	"log"
	"os"
	"path/filepath"
	"prompt-kade/database"
	"prompt-kade/models"
	"prompt-kade/storage"
	"strings"

	"github.com/google/uuid"
)

type PromptOrchestrator struct {
	DB      *database.D1Client
	Storage *storage.R2Client
}

func NewPromptOrchestrator(db *database.D1Client, store *storage.R2Client) *PromptOrchestrator {
	return &PromptOrchestrator{
		DB:      db,
		Storage: store,
	}
}

// SavePromptWithImage handles the file upload and the database entry together
func (s *PromptOrchestrator) SavePromptWithImage(p models.Prompt, fileData []byte, fileName string, contentType string) error {
	// 1. Generate a unique key for R2 to avoid name collisions
	// Format: prompts/uuid_original-name.ext
	fileExt := filepath.Ext(fileName)
	uniqueKey := fmt.Sprintf("prompts/%s%s", uuid.New().String(), fileExt)

	// 2. Upload to R2
	err := s.Storage.UploadObject(uniqueKey, fileData, contentType)
	if err != nil {
		return fmt.Errorf("failed to upload image: %w", err)
	}

	// 3. Set the public URL in our model before saving to D1
	p.ImageURL = s.Storage.GetPublicURL(uniqueKey)

	// 4. Save to D1 (using your existing Save logic)
	// This uses the batch SQL approach we wrote earlier
	promptService := &PromptService{DB: s.DB}
	return promptService.Create(p)
}

// DeletePromptWithMedia removes the database record and the associated file from R2
func (s *PromptOrchestrator) DeletePromptWithMedia(id int) error {
	promptSvc := &PromptService{DB: s.DB}

	// 1. Get the image link using the integer ID
	oldURL, err := promptSvc.GetImageLink(id)

	if err == nil && oldURL != "" {
		key := s.extractKeyFromURL(oldURL)

		// 2. Clean up R2
		errR2 := s.Storage.DeleteObject(key)
		if errR2 != nil {
			log.Printf("Non-critical cleanup error: %v", errR2)
		}
	}

	// 3. Delete from D1
	return promptSvc.Delete(id)
}

// extractKeyFromURL is a helper to turn "https://assets.com/prompts/uuid.png" -> "prompts/uuid.png"
func (s *PromptOrchestrator) extractKeyFromURL(fullURL string) string {
	domain := os.Getenv("CLOUDFLARE_R2_PUBLIC_DOMAIN")
	// Removes the protocol and domain to get the R2 Object Key
	prefix := fmt.Sprintf("https://%s/", domain)
	return strings.Replace(fullURL, prefix, "", 1)
}

func (s *PromptOrchestrator) UpdatePromptWithImage(p models.Prompt, fileData []byte, fileName string, contentType string) error {
	promptSvc := &PromptService{DB: s.DB}

	// 1. Check for an existing image to clean up
	// We use the int ID to fetch just the image_url string
	oldURL, err := promptSvc.GetImageLink(p.ID)

	// 2. If an old image exists, delete it from R2 to prevent orphaned files
	if err == nil && oldURL != "" {
		oldKey := s.extractKeyFromURL(oldURL)

		// Attempt deletion; we log but don't block the update if deletion fails
		if errR2 := s.Storage.DeleteObject(oldKey); errR2 != nil {
			fmt.Printf("Warning: Could not delete old R2 object %s: %v\n", oldKey, errR2)
		}
	}

	// 3. Generate a new unique key for the replacement image
	fileExt := filepath.Ext(fileName)
	newKey := fmt.Sprintf("prompts/%s%s", uuid.New().String(), fileExt)

	// 4. Upload the new image to R2
	if err := s.Storage.UploadObject(newKey, fileData, contentType); err != nil {
		return fmt.Errorf("failed to upload new image: %w", err)
	}

	// 5. Update the model with the new URL
	p.ImageURL = s.Storage.GetPublicURL(newKey)

	// 6. Save the updated record to D1
	// Your Save logic handles the "Update" part via ON CONFLICT or UPDATE statement
	return promptSvc.Save(p)
}
