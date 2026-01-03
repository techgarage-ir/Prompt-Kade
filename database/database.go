package database

import (
	"context"
	"fmt"
	"log"
	"os"

	"github.com/cloudflare/cloudflare-go/v6"
	"github.com/cloudflare/cloudflare-go/v6/d1"
	"github.com/cloudflare/cloudflare-go/v6/option"
	"github.com/cloudflare/cloudflare-go/v6/packages/pagination"
)

type D1Client struct {
	api        *cloudflare.Client
	accountID  string
	databaseID string
	ctx        context.Context
}

// NewClient initializes the Cloudflare API client for D1 interactions
func NewClient() *D1Client {
	// Credentials should ideally be loaded from environment variables
	apiToken := os.Getenv("CLOUDFLARE_API_TOKEN")
	accountID := os.Getenv("CLOUDFLARE_ACCOUNT_ID")
	databaseID := os.Getenv("CLOUDFLARE_DATABASE_ID")

	if apiToken == "" || accountID == "" || databaseID == "" {
		log.Fatal("Cloudflare credentials (Token, AccountID, DatabaseID) must be set in environment variables")
	}

	// Initialize the Cloudflare API client
	api := cloudflare.NewClient(
		option.WithAPIToken(apiToken),
	)

	log.Println("Cloudflare D1 client initialized successfully")

	return &D1Client{
		ctx:        context.Background(),
		api:        api,
		accountID:  accountID,
		databaseID: databaseID,
	}
}

func (c *D1Client) InitializeDB() error {
	// We use a single batch query to ensure atomicity and reduce API roundtrips to Cloudflare.
	schema := `
		-- 1. Master Table for Prompt Types (Text, Image, etc.)
		CREATE TABLE IF NOT EXISTS prompt_types (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			slug TEXT UNIQUE NOT NULL,
			label TEXT NOT NULL,
			badge_color TEXT NOT NULL
		);

		-- 2. Master Table for AI Models
		CREATE TABLE IF NOT EXISTS models (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL,
			icon_class TEXT
		);

		-- 3. Master Table for Tags/Categories
		CREATE TABLE IF NOT EXISTS tags (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			name TEXT UNIQUE NOT NULL
		);

		-- 4. Main Prompts Table
		CREATE TABLE IF NOT EXISTS prompts (
			id INTEGER PRIMARY KEY AUTOINCREMENT,
			title TEXT NOT NULL,
			type_id INTEGER,
			content TEXT NOT NULL,
			image_url TEXT,
			created_at DATETIME DEFAULT CURRENT_TIMESTAMP,
			FOREIGN KEY (type_id) REFERENCES prompt_types(id)
		);

		-- 5. Junction Table: Prompts <-> Models
		CREATE TABLE IF NOT EXISTS prompt_models (
			prompt_id INTEGER,
			model_id INTEGER,
			PRIMARY KEY (prompt_id, model_id),
			FOREIGN KEY (prompt_id) REFERENCES prompts(id) ON DELETE CASCADE,
			FOREIGN KEY (model_id) REFERENCES models(id) ON DELETE CASCADE
		);

		-- 6. Junction Table: Prompts <-> Tags
		CREATE TABLE IF NOT EXISTS prompt_tags (
			prompt_id INTEGER,
			tag_id INTEGER,
			PRIMARY KEY (prompt_id, tag_id),
			FOREIGN KEY (prompt_id) REFERENCES prompts(id) ON DELETE CASCADE,
			FOREIGN KEY (tag_id) REFERENCES tags(id) ON DELETE CASCADE
		);
	`

	// Execute the batch SQL on Cloudflare D1
	result, err := c.QueryRawD1(schema)
	if err != nil {
		return err
	}

	log.Println("Successfully initialized D1 database tables.")
	log.Println(result)
	return nil
}

func (c *D1Client) SeedDB() error {
	schema := `
		-- SEED DATA: Populate Types and Models if they don't exist
		INSERT OR IGNORE INTO prompt_types (slug, label, badge_color) VALUES 
		('text-to-text', 'Text-to-Text', 'text-bg-info'),
		('text-to-image', 'Text-to-Image', 'text-bg-warning'),
		('text-to-video', 'Text-to-Video', 'text-bg-danger');

		INSERT OR IGNORE INTO models (name, icon_class) VALUES 
		('ChatGPT', 'ri-openai-line'),
		('Gemini', 'ri-gemini-line'),
		('Claude', 'ri-anthropic-line'),
		('Midjourney', 'ri-image-line');

		INSERT OR IGNORE INTO tags (name) VALUES 
		('Coding'),
		('XMass'),
		('Yalda'),
		('Nowruz'),
		('Product Introduction'),
		('SEO');
	`

	// Execute the batch SQL on Cloudflare D1
	result, err := c.QueryD1(schema)
	if err != nil {
		return err
	}

	log.Println("Successfully seed data.")
	log.Println(result)
	return nil
}

func (c *D1Client) ListDatabases() ([]string, error) {
	// Prepare parameters for the List request.
	// You can specify optional filters like 'Name', 'Page', 'PerPage' in D1.DatabaseListParams
	var output []string
	params := d1.DatabaseListParams{
		AccountID: cloudflare.F(c.accountID),
		// Optional: filter by database name
		// Name: cloudflare.F("my-specific-database"),
	}

	// Call the List method
	databases, err := c.api.D1.Database.List(context.TODO(), params)
	if err != nil {
		return nil, err
	}

	fmt.Println("D1 Databases found:")
	// Iterate over the results and print database details
	for _, db := range databases.Result {
		output = append(output, db.Name)
		fmt.Printf("- Name: %s, UUID: %s, Created At: %s\n", db.Name, db.UUID, db.CreatedAt)
	}
	return output, nil
}

func (c *D1Client) QueryD1(querySQL string) (*pagination.SinglePage[d1.QueryResult], error) {
	// Define query parameters
	params := d1.DatabaseQueryParams{
		AccountID: cloudflare.String(c.accountID),
		Body: d1.DatabaseQueryParamsBodyD1SingleQuery{
			Sql: cloudflare.String(querySQL),
		},
	}

	// Execute the query
	return c.api.D1.Database.Query(c.ctx, c.databaseID, params)
}

func (c *D1Client) QueryBatchD1(queries []string) (*pagination.SinglePage[d1.QueryResult], error) {
	// Define querySQL
	querySQL := make([]d1.DatabaseQueryParamsBodyMultipleQueriesBatch, len(queries))
	for i, query := range queries {
		querySQL[i] = d1.DatabaseQueryParamsBodyMultipleQueriesBatch{
			Sql: cloudflare.String(query),
		}
	}

	// Define query parameters
	params := d1.DatabaseQueryParams{
		AccountID: cloudflare.String(c.accountID),
		Body: d1.DatabaseQueryParamsBodyMultipleQueries{
			Batch: cloudflare.F(querySQL),
		},
	}

	// Execute the batch query
	return c.api.D1.Database.Query(c.ctx, c.databaseID, params)
}

func (c *D1Client) QueryRawD1(querySQL string) (*pagination.SinglePage[d1.DatabaseRawResponse], error) {
	// Define query parameters
	params := d1.DatabaseRawParams{
		AccountID: cloudflare.String(c.accountID),
		Body: d1.DatabaseRawParamsBodyD1SingleQuery{
			Sql: cloudflare.String(querySQL),
		},
	}

	// Execute the raw query
	return c.api.D1.Database.Raw(c.ctx, c.databaseID, params)
}
