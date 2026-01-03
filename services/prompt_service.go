package services

import (
	"fmt"
	"prompt-kade/database"
	"prompt-kade/models"
	"prompt-kade/utils"
	"strings"

	"github.com/cmatthias/mapstructure"
)

type PromptService struct {
	DB *database.D1Client
}

func (s *PromptService) GetAll() (*[]models.Prompt, error) {
	sql := `
		SELECT 
			p.*,
			-- Aggregate prompt type into a single JSON object
			(SELECT json_object(
				'id', pt.id, 
				'slug', pt.slug, 
				'label', pt.label, 
				'badge_color', pt.badge_color
			) FROM prompt_types pt WHERE pt.id = p.type_id) as type_json,
			
			-- Existing models aggregation
			(SELECT json_group_array(json_object(
				'id', m.id, 
				'name', m.name, 
				'icon_class', m.icon_class
			)) FROM prompt_models pm 
			JOIN models m ON pm.model_id = m.id 
			WHERE pm.prompt_id = p.id) as models_json,
			
			-- Existing tags aggregation
			(SELECT json_group_array(json_object(
				'id', t.id, 
				'name', t.name
			)) FROM prompt_tags ptg 
			JOIN tags t ON ptg.tag_id = t.id 
			WHERE ptg.prompt_id = p.id) as tags_json

		FROM prompts p
		ORDER BY p.created_at DESC;`
	res, err := s.DB.QueryD1(sql)
	if err != nil {
		return nil, err
	}

	var items []models.Prompt
	for _, table := range res.Result {
		for _, row := range table.Results {
			// Convert the generic map into JSON bytes first
			var item models.Prompt
			// Unmarshal the JSON bytes into your concrete Go struct
			if err := utils.Mapper(row, &item); err != nil {
				return nil, fmt.Errorf("failed to unmarshal row into struct: %w", err)
			}
			items = append(items, item)
		}
	}
	return &items, nil
}

func (s *PromptService) Create(p models.Prompt) error {
	return s.CreateSafe(p)
	var sql strings.Builder
	fmt.Fprintf(&sql, `
		INSERT INTO prompts (id, title, type_id, content, image_url) 
		VALUES ('%d', '%s', %d, '%s', '%s');
	`, p.ID, p.Title, p.TypeID, p.Content, p.ImageURL)

	// Attach Tags and Models in the same batch
	for _, tag := range p.Tags {
		fmt.Fprintf(&sql, "INSERT INTO prompt_tags (prompt_id, tag_id) VALUES ('%d', %d); ", p.ID, tag.ID)
	}
	for _, model := range p.Models {
		fmt.Fprintf(&sql, "INSERT INTO prompt_models (prompt_id, model_id) VALUES ('%d', %d); ", p.ID, model.ID)
	}

	_, err := s.DB.QueryD1(sql.String())
	return err
}

func (s *PromptService) CreateSafe(p models.Prompt) error {
	var statements []string

	// 1. Insert the main Prompt
	promptStmt := fmt.Sprintf(
		"INSERT INTO prompts (title, type_id, content, image_url) VALUES (%s, %d, %s, %s);",
		quoteSQL(p.Title), p.TypeID, quoteSQL(p.Content), quoteSQL(p.ImageURL),
	)
	statements = append(statements, promptStmt)

	// 2. Attach Tags
	// We use (SELECT MAX(id) FROM prompts) to ensure we always get the
	// specific prompt we just created, regardless of how many tags we insert.
	for _, tag := range p.Tags {
		tagStmt := fmt.Sprintf(
			"INSERT INTO prompt_tags (prompt_id, tag_id) VALUES ((SELECT id FROM prompts ORDER BY id DESC LIMIT 1), %d);",
			tag.ID,
		)
		statements = append(statements, tagStmt)
	}

	// 3. Attach Models
	for _, model := range p.Models {
		modelStmt := fmt.Sprintf(
			"INSERT INTO prompt_models (prompt_id, model_id) VALUES ((SELECT id FROM prompts ORDER BY id DESC LIMIT 1), %d);",
			model.ID,
		)
		statements = append(statements, modelStmt)
	}

	// 4. Execute all as a single Batch
	// In Cloudflare D1, sending an array of statements ensures they run in one transaction
	_, err := s.DB.QueryBatchD1(statements)
	return err
}

// Helper to handle nulls and escape single quotes for SQLite
func quoteSQL(s string) string {
	if s == "" {
		return "NULL"
	}
	return "'" + strings.ReplaceAll(s, "'", "''") + "'"
}

func (s *PromptService) Save(p models.Prompt) error {
	// 1. Update the main prompt record
	// We use the integer ID (%d) without quotes
	mainSQL := fmt.Sprintf(`
		UPDATE prompts 
		SET title='%s', content='%s', type_id=%d, image_url='%s' 
		WHERE id=%d;
	`, p.Title, p.Content, p.TypeID, p.ImageURL, p.ID)

	// 2. Prepare slices of IDs for the junction tables
	var tagIDs []int
	for _, t := range p.Tags {
		tagIDs = append(tagIDs, t.ID)
	}

	var modelIDs []int
	for _, m := range p.Models {
		modelIDs = append(modelIDs, m.ID)
	}

	// 3. Clear and Re-link Tags/Models in the same batch as the update
	// We append the strings to execute in one transaction
	sql := mainSQL + s.buildRelinkSQL(p.ID, tagIDs, modelIDs)

	_, err := s.DB.QueryD1(sql)
	return err
}

// Private helper to build the junction SQL strings
func (s *PromptService) buildRelinkSQL(promptID int, tagIDs []int, modelIDs []int) string {
	var sql strings.Builder
	fmt.Fprintf(&sql, "DELETE FROM prompt_tags WHERE prompt_id = %d; ", promptID)
	fmt.Fprintf(&sql, "DELETE FROM prompt_models WHERE prompt_id = %d; ", promptID)

	for _, tid := range tagIDs {
		fmt.Fprintf(&sql, "INSERT INTO prompt_tags (prompt_id, tag_id) VALUES (%d, %d); ", promptID, tid)
	}
	for _, mid := range modelIDs {
		fmt.Fprintf(&sql, "INSERT INTO prompt_models (prompt_id, model_id) VALUES (%d, %d); ", promptID, mid)
	}
	return sql.String()
}

func (s *PromptService) Delete(id int) error {
	_, err := s.DB.QueryD1(fmt.Sprintf("DELETE FROM prompts WHERE id = '%d';", id))
	return err
}

// GetImageLink now accepts an int id
func (s *PromptService) GetImageLink(id int) (string, error) {
	// No quotes around %d for integer primary keys
	sql := fmt.Sprintf("SELECT image_url FROM prompts WHERE id = %d LIMIT 1;", id)

	res, err := s.DB.QueryD1(sql)
	if err != nil {
		return "", err
	}

	if len(res.Result) == 0 {
		return "", fmt.Errorf("prompt with id %d not found", id)
	}

	table := res.Result[0]
	if len(table.Results) == 0 {
		return "", fmt.Errorf("prompt with id %d not found", id)
	}

	row := table.Results[0]
	var item models.Prompt
	if err := mapstructure.Decode(row, &item); err != nil {
		return "", fmt.Errorf("failed to unmarshal row into struct: %w", err)
	}
	return item.ImageURL, nil
}

func (s *PromptService) RelinkRelations(promptID int, tagIDs []int, modelIDs []int) error {
	// 1. Start with clearing existing associations
	// This ensures we don't get 'UNIQUE constraint failed' errors
	var sql strings.Builder
	fmt.Fprintf(&sql, `
		DELETE FROM prompt_tags WHERE prompt_id = %d;
		DELETE FROM prompt_models WHERE prompt_id = %d;
	`, promptID, promptID)

	// 2. Build Insert statements for Tags
	for _, tID := range tagIDs {
		fmt.Fprintf(&sql, "INSERT INTO prompt_tags (prompt_id, tag_id) VALUES (%d, %d); ", promptID, tID)
	}

	// 3. Build Insert statements for Models
	for _, mID := range modelIDs {
		fmt.Fprintf(&sql, "INSERT INTO prompt_models (prompt_id, model_id) VALUES (%d, %d); ", promptID, mID)
	}

	// 4. Execute everything in one D1 round-trip
	_, err := s.DB.QueryD1(sql.String())
	return err
}

func (s *PromptService) Search(title string, typeID int, tagIDs []int, modelIDs []int) ([]models.Prompt, error) {
	// 1. Base Query with JSON subqueries
	sql := `
		SELECT 
			p.*, pt.label as type_label, pt.badge_color,
			(SELECT json_group_array(json_object('id', m.id, 'name', m.name, 'icon_class', m.icon_class))
			 FROM prompt_models pm JOIN models m ON pm.model_id = m.id WHERE pm.prompt_id = p.id) as models_json,
			(SELECT json_group_array(json_object('id', t.id, 'name', t.name))
			 FROM prompt_tags ptg JOIN tags t ON ptg.tag_id = t.id WHERE ptg.prompt_id = p.id) as tags_json
		FROM prompts p
		JOIN prompt_types pt ON p.type_id = pt.id
		WHERE 1=1`

	// 2. Dynamic Filtering
	if title != "" {
		sql += fmt.Sprintf(" AND p.title LIKE '%%%s%%'", title)
	}

	if typeID > 0 {
		sql += fmt.Sprintf(" AND p.type_id = %d", typeID)
	}

	// Filter by Tags (Requires a subquery to check existence in junction table)
	if len(tagIDs) > 0 {
		tagList := strings.Trim(strings.Join(strings.Fields(fmt.Sprint(tagIDs)), ","), "[]")
		sql += fmt.Sprintf(" AND p.id IN (SELECT prompt_id FROM prompt_tags WHERE tag_id IN (%s))", tagList)
	}

	// Filter by Models
	if len(modelIDs) > 0 {
		modelList := strings.Trim(strings.Join(strings.Fields(fmt.Sprint(modelIDs)), ","), "[]")
		sql += fmt.Sprintf(" AND p.id IN (SELECT prompt_id FROM prompt_models WHERE model_id IN (%s))", modelList)
	}

	sql += " ORDER BY p.created_at DESC;"

	// 3. Execute and Map
	res, err := s.DB.QueryD1(sql)
	if err != nil {
		return nil, err
	}

	var items []models.Prompt
	for _, table := range res.Result {
		for _, row := range table.Results {
			// Convert the generic map into JSON bytes first
			var item models.Prompt
			// Unmarshal the JSON bytes into your concrete Go struct
			if err := mapstructure.Decode(row, &item); err != nil {
				return nil, fmt.Errorf("failed to unmarshal row into struct: %w", err)
			}
			fmt.Println(row)
			items = append(items, item)
		}
	}

	return items, nil
}
