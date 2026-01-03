package services

import (
	"fmt"
	"prompt-kade/database"
	"prompt-kade/models"

	"github.com/cmatthias/mapstructure"
)

type TagService struct {
	DB *database.D1Client
}

func (s *TagService) GetAll() (*[]models.Tag, error) {
	sql := "SELECT id, name FROM tags ORDER BY name ASC;"
	res, err := s.DB.QueryD1(sql)
	if err != nil {
		return nil, err
	}

	var items []models.Tag
	for _, table := range res.Result {
		for _, row := range table.Results {
			// Convert the generic map into JSON bytes first
			var item models.Tag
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

func (s *TagService) Create(name string) error {
	_, err := s.DB.QueryD1(fmt.Sprintf("INSERT OR IGNORE INTO tags (name) VALUES ('%s');", name))
	return err
}
