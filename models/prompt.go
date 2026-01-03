package models

import (
	"encoding/json"
	"time"
)

// PromptType represents the category of the prompt (Text, Image, etc.)
type PromptType struct {
	ID         int    `json:"id"`
	Slug       string `json:"slug"`
	Label      string `json:"label"`
	BadgeColor string `json:"badge_color" mapstructure:"badge_color"`
}

// ModelEntity represents an AI Model like ChatGPT or Gemini
type ModelEntity struct {
	ID        int    `json:"id"`
	Name      string `json:"name"`
	IconClass string `json:"icon_class" mapstructure:"icon_class"`
}

// Tag represents a category/tag
type Tag struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Prompt is the main entity combining everything
type Prompt struct {
	ID        int           `json:"id"`
	Title     string        `json:"title"`
	Content   string        `json:"content"`
	ImageURL  string        `json:"image_url" mapstructure:"image_url"`
	TypeID    int           `json:"type_id" mapstructure:"type_id"`
	Type      PromptType    `json:"type" mapstructure:"type_json"`
	Models    []ModelEntity `json:"models" mapstructure:"models_json"`
	Tags      []Tag         `json:"tags" mapstructure:"tags_json"`
	CreatedAt time.Time     `json:"created_at" mapstructure:"created_at"`
}

// MapPromptRow converts a single D1 result row into a Prompt struct
func MapPromptRow(row map[string]any) (Prompt, error) {
	p := Prompt{}

	// Basic fields with type assertion
	if v, ok := row["id"].(int); ok {
		p.ID = v
	}
	if v, ok := row["title"].(string); ok {
		p.Title = v
	}
	if v, ok := row["content"].(string); ok {
		p.Content = v
	}
	if v, ok := row["image_url"].(string); ok {
		p.ImageURL = v
	}

	// Handling CreatedAt (SQLite returns strings)
	if v, ok := row["created_at"].(string); ok {
		t, _ := time.Parse("2006-01-02 15:04:05", v)
		p.CreatedAt = t
	}

	// Map Nested Type
	p.Type = PromptType{
		ID:         int(row["type_id"].(float64)), // D1 numbers often come as float64
		Label:      row["type_label"].(string),
		BadgeColor: row["badge_color"].(string),
	}

	// Map JSON Arrays from SQL (json_group_array)
	if modelsJson, ok := row["models_json"].(string); ok && modelsJson != "" {
		json.Unmarshal([]byte(modelsJson), &p.Models)
	}

	if tagsJson, ok := row["tags_json"].(string); ok && tagsJson != "" {
		json.Unmarshal([]byte(tagsJson), &p.Tags)
	}

	return p, nil
}

// MapTags converts raw D1 rows to Tag structs
func MapTags(results []map[string]any) []Tag {
	tags := make([]Tag, 0)
	for _, row := range results {
		tags = append(tags, Tag{
			ID:   int(row["id"].(float64)),
			Name: row["name"].(string),
		})
	}
	return tags
}
