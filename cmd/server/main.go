package main

import (
	"log"
	"net/http"

	"github.com/gofiber/fiber/v3"
	"server-cari-kerja/internal/config"
	"server-cari-kerja/internal/database"
	"server-cari-kerja/internal/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("failed to load config: %v", err)
	}

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("failed to connect database: %v", err)
	}
	defer func() {
		if closeErr := db.Close(); closeErr != nil {
			log.Printf("failed to close database connection: %v", closeErr)
		}
	}()

	app := fiber.New()
	app.Get("/", func(ctx fiber.Ctx) error {
		return ctx.Status(http.StatusOK).JSON(fiber.Map{
			"message": "server cari kerja is running",
		})
	})

	routes.Register(app)

	if err := app.Listen(":" + cfg.AppPort); err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}
