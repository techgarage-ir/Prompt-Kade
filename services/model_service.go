package services

import (
	"fmt"
	"prompt-kade/database"
	"prompt-kade/models"

	"github.com/cmatthias/mapstructure"
)

type ModelService struct {
	DB *database.D1Client
}

// GetAll retrieves all AI models for the filter sidebar or selection dropdowns
func (s *ModelService) GetAll() (*[]models.ModelEntity, error) {
	sql := "SELECT id, name, icon_class FROM models ORDER BY name ASC;"
	res, err := s.DB.QueryD1(sql)
	if err != nil {
		return nil, err
	}

	var items []models.ModelEntity
	for _, table := range res.Result {
		for _, row := range table.Results {
			// Convert the generic map into JSON bytes first
			var item models.ModelEntity
			// Unmarshal the JSON bytes into your concrete Go struct
			if err := mapstructure.Decode(row, &item); err != nil {
				return nil, fmt.Errorf("failed to unmarshal row into struct: %w", err)
			}
			items = append(items, item)
		}
	}
	return &items, nil
}

// Create adds a new AI model to the system
func (s *ModelService) Create(m models.ModelEntity) error {
	sql := fmt.Sprintf(
		"INSERT INTO models (name, icon_class) VALUES ('%s', '%s');",
		m.Name, m.IconClass,
	)
	_, err := s.DB.QueryD1(sql)
	return err
}

// Update modifies an existing model's details
func (s *ModelService) Update(m models.ModelEntity) error {
	sql := fmt.Sprintf(
		"UPDATE models SET name='%s', icon_class='%s' WHERE id=%d;",
		m.Name, m.IconClass, m.ID,
	)
	_, err := s.DB.QueryD1(sql)
	return err
}

// Delete removes a model (junction table links will be removed by ON DELETE CASCADE)
func (s *ModelService) Delete(id int) error {
	sql := fmt.Sprintf("DELETE FROM models WHERE id = %d;", id)
	_, err := s.DB.QueryD1(sql)
	return err
}
