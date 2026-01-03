package services

import (
	"fmt"
	"prompt-kade/database"
	"prompt-kade/models"

	"github.com/cmatthias/mapstructure"
)

type TypeService struct {
	DB *database.D1Client
}

// GetAll retrieves all prompt types and their UI styling
func (s *TypeService) GetAll() (*[]models.PromptType, error) {
	sql := "SELECT id, slug, label, badge_color FROM prompt_types ORDER BY label ASC;"
	res, err := s.DB.QueryD1(sql)
	if err != nil {
		return nil, err
	}

	var items []models.PromptType
	for _, table := range res.Result {
		for _, row := range table.Results {
			// Convert the generic map into JSON bytes first
			var item models.PromptType
			// Unmarshal the JSON bytes into your concrete Go struct
			if err := mapstructure.Decode(row, &item); err != nil {
				return nil, fmt.Errorf("failed to unmarshal row into struct: %w", err)
			}
			fmt.Println(row)
			items = append(items, item)
		}
	}
	return &items, nil
}

// Create adds a new type (e.g., 'text-to-video')
func (s *TypeService) Create(t models.PromptType) error {
	sql := fmt.Sprintf(
		"INSERT INTO prompt_types (slug, label, badge_color) VALUES ('%s', '%s', '%s');",
		t.Slug, t.Label, t.BadgeColor,
	)
	_, err := s.DB.QueryD1(sql)
	return err
}

// Update allows changing badge colors or labels globally
func (s *TypeService) Update(t models.PromptType) error {
	sql := fmt.Sprintf(
		"UPDATE prompt_types SET label='%s', badge_color='%s' WHERE id=%d;",
		t.Label, t.BadgeColor, t.ID,
	)
	_, err := s.DB.QueryD1(sql)
	return err
}

// Delete removes a prompt type
func (s *TypeService) Delete(id int) error {
	sql := fmt.Sprintf("DELETE FROM prompt_types WHERE id = %d;", id)
	_, err := s.DB.QueryD1(sql)
	return err
}
