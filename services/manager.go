package services

import "prompt-kade/database"

type Manager struct {
	Prompts *PromptService
	Tags    *TagService
	Types   *TypeService
	Models  *ModelService
}

func NewManager(db *database.D1Client) *Manager {
	return &Manager{
		Prompts: &PromptService{DB: db},
		Tags:    &TagService{DB: db},
		Types:   &TypeService{DB: db},
		Models:  &ModelService{DB: db},
	}
}
