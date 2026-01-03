package routes

import (
	"prompt-kade/models"
	"prompt-kade/services"
	"strconv"

	"github.com/gofiber/fiber/v2"
)

type addRequest struct {
	Title   string `form:"title"`
	Content string `form:"content"`
	TypeID  int    `form:"type_id"`
	Image   string `form:"image"`
	Tags    []int  `form:"tag_ids"`
	Models  []int  `form:"model_ids"`
}

func SetupRoutes(app *fiber.App, srv *services.Manager, orch *services.PromptOrchestrator) {
	// Middleware
	app.Static("/", "./public")

	// Routes
	app.Get("/", func(c *fiber.Ctx) error {
		// 1. Get data from service
		prompts, err := srv.Prompts.GetAll()
		if err != nil {
			return err
		}

		aiModels, err := srv.Models.GetAll()
		if err != nil {
			return err
		}

		tags, err := srv.Tags.GetAll()
		if err != nil {
			return err
		}

		types, err := srv.Types.GetAll()
		if err != nil {
			return err
		}

		// 2. Render the index.html file from /views
		return c.Render("index", fiber.Map{
			"Title":          "Prompt Kade",
			"Prompts":        prompts,
			"Models":         aiModels,
			"Tags":           tags,
			"Types":          types,
			"VisiblePrompts": len(*prompts),
			"TotalPrompts":   len(*prompts),
		})
	})

	api := app.Group("/api")

	// --- Metadata Routes ---

	// Tags
	api.Get("/tags", func(c *fiber.Ctx) error {
		tags, err := srv.Tags.GetAll()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(tags)
	})

	// Models
	api.Get("/models", func(c *fiber.Ctx) error {
		models, err := srv.Models.GetAll()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(models)
	})

	// Types
	api.Get("/types", func(c *fiber.Ctx) error {
		types, err := srv.Types.GetAll()
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(types)
	})

	// --- Prompt Routes ---

	// Search & List
	api.Get("/prompts", func(c *fiber.Ctx) error {
		q := c.Query("q")
		typeID := c.QueryInt("type")
		tagIDsStr := c.Query("tags", "")
		tagIDs := make([]int, 0)
		if tagIDsStr != "" {
			if id, err := strconv.Atoi(tagIDsStr); err == nil {
				tagIDs = append(tagIDs, id)
			}
		}
		modelIDsStr := c.Query("models", "")
		modelIDs := make([]int, 0)
		if modelIDsStr != "" {
			if id, err := strconv.Atoi(modelIDsStr); err == nil {
				modelIDs = append(modelIDs, id)
			}
		}

		results, err := srv.Prompts.Search(q, typeID, tagIDs, modelIDs)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(results)
	})

	// Create with Image Upload
	api.Post("/prompts", func(c *fiber.Ctx) error {
		data := new(addRequest)

		// Parse the request body into the struct
		if err := c.BodyParser(data); err != nil {
			return c.Status(400).SendString(err.Error())
		}

		p := models.Prompt{}

		// Manually parsing fields since it's multipart/form-data
		/*p.Title = c.FormValue("title")
		p.Content = c.FormValue("content")
		p.Models = []models.ModelEntity{}
		p.Tags = []models.Tag{}
		p.TypeID, _ = strconv.Atoi(c.FormValue("type_id"))*/
		p.Title = data.Title
		p.Content = data.Content
		p.TypeID = data.TypeID
		p.Models = []models.ModelEntity{}
		p.Tags = []models.Tag{}

		for _, m := range data.Models {
			p.Models = append(p.Models, models.ModelEntity{
				ID: m,
			})
		}
		for _, t := range data.Tags {
			p.Tags = append(p.Tags, models.Tag{
				ID: t,
			})
		}

		// Note: Parsing Tags and Models from form would require
		// a loop or a JSON string field depending on your frontend

		file, err := c.FormFile("image")
		if err != nil {
			return c.Status(400).JSON(fiber.Map{"error": "Image is required"})
		}

		f, _ := file.Open()
		defer f.Close()
		buffer := make([]byte, file.Size)
		f.Read(buffer)

		err = orch.SavePromptWithImage(p, buffer, file.Filename, file.Header.Get("Content-Type"))
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.Status(201).JSON(fiber.Map{"status": "success"})
	})

	// Update with Optional Image Replacement
	api.Put("/prompts/:id", func(c *fiber.Ctx) error {
		id, _ := c.ParamsInt("id")
		data := new(addRequest)

		// Parse the request body into the struct
		if err := c.BodyParser(data); err != nil {
			return c.Status(400).SendString(err.Error())
		}

		p := models.Prompt{ID: id}

		p.Title = data.Title
		p.Content = data.Content
		p.TypeID = data.TypeID
		p.Models = []models.ModelEntity{}
		p.Tags = []models.Tag{}

		for _, m := range data.Models {
			p.Models = append(p.Models, models.ModelEntity{
				ID: m,
			})
		}
		for _, t := range data.Tags {
			p.Tags = append(p.Tags, models.Tag{
				ID: t,
			})
		}

		file, err := c.FormFile("image")
		if err == nil {
			// New image provided: use Orchestrator to handle cleanup and upload
			f, _ := file.Open()
			defer f.Close()
			buffer := make([]byte, file.Size)
			f.Read(buffer)

			err = orch.UpdatePromptWithImage(p, buffer, file.Filename, file.Header.Get("Content-Type"))
		} else {
			// No new image: just update the D1 text/metadata
			err = srv.Prompts.Save(p)
		}

		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}
		return c.JSON(fiber.Map{"status": "updated"})
	})

	// Delete with Media Cleanup
	api.Delete("/prompts/:id", func(c *fiber.Ctx) error {
		id, _ := c.ParamsInt("id")

		err := orch.DeletePromptWithMedia(id)
		if err != nil {
			return c.Status(500).JSON(fiber.Map{"error": err.Error()})
		}

		return c.SendStatus(204)
	})
}
