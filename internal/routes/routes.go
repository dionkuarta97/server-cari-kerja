package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v3"
	"server-cari-kerja/internal/config"
	"server-cari-kerja/internal/jwtutil"
)

// Register mengikat route global (health, dll.) dan mendelegasikan ke modul per-domain.
func Register(app *fiber.App, db *sql.DB, cfg *config.Config) {
	issuer := jwtutil.NewIssuer(cfg.JWTSecret, cfg.JWTExpires)

	app.Get("/health", func(ctx fiber.Ctx) error {
		return ctx.JSON(fiber.Map{
			"status": "ok",
		})
	})

	RegisterUserRoutes(app, db, issuer)
}
