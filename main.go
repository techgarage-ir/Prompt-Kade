package main

import (
	"log"
	"os"
	"prompt-kade/database"
	"prompt-kade/routes"
	"prompt-kade/services"
	"prompt-kade/storage"
	"time"

	minifier "github.com/beyer-stefan/gofiber-minifier"
	"github.com/gofiber/fiber/v2"
	"github.com/gofiber/fiber/v2/middleware/cache"
	"github.com/gofiber/fiber/v2/middleware/cors"
	"github.com/gofiber/fiber/v2/middleware/logger"
	"github.com/gofiber/template/html/v2"
	"github.com/joho/godotenv"
)

func main() {
	// 1. Load Environment Variables (.env file)
	if err := godotenv.Load(); err != nil {
		log.Println("No .env file found, reading from system environment")
	}

	// 2. Initialize Database Client (D1)
	d1Client := database.NewClient() // Ensure this returns your *database.D1Client
	log.Println("Database client connected")

	// 3. Initialize Storage Client (R2 + S3)
	r2Client := storage.NewClient()
	if err := r2Client.InitializeBucket(); err != nil {
		log.Fatalf("Failed to initialize R2 bucket: %v", err)
	}
	log.Println("Storage client connected")

	// 4. Initialize Services
	// Manager handles simple CRUD (Tags, Models, Types)
	serviceManager := services.NewManager(d1Client)

	// Orchestrator handles complex D1 + R2 logic
	orchestrator := services.NewPromptOrchestrator(d1Client, r2Client)

	// 5. Setup Fiber App
	funcs := map[string]any{
		"formatTime": func(t time.Time, layout string) string {
			return t.Format(layout)
		},
	}
	engine := html.New("./views", ".html")
	engine.AddFuncMap(funcs)

	app := fiber.New(fiber.Config{
		AppName: "Prompt Kade",
		Views:   engine,
	})

	// Middleware
	app.Use(logger.New())
	app.Use(cors.New(cors.Config{
		AllowOrigins: "*", // Adjust for production
		AllowHeaders: "Origin, Content-Type, Accept",
	}))

	// Configure minifier
	app.Use(minifier.New(minifier.Config{
		MinifyHTML:       true,
		MinifyCSS:        true,
		MinifyJS:         true,
		MinifyJSON:       true,
		SuppressWarnings: true,
	}))

	// Configure cache
	assets := app.Group("/assets")
	assets.Use(cache.New(cache.Config{
		Next: func(c *fiber.Ctx) bool {
			// Don't cache if there's a query string (like search results)
			return c.Query("q") != ""
		},
		Expiration:   10 * time.Minute,
		CacheControl: true,
	}))

	// 6. Register Routes
	routes.SetupRoutes(app, serviceManager, orchestrator)

	// 7. Start Server
	port := os.Getenv("PORT")
	if port == "" {
		port = "3000"
	}

	log.Printf("Server starting on port %s...", port)
	if err := app.Listen(":" + port); err != nil {
		log.Fatalf("Failed to start server: %v", err)
	}
}
