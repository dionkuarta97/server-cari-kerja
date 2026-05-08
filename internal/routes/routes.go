package routes

import (
	"github.com/gofiber/fiber/v3"
	"server-cari-kerja/internal/controller"
	"server-cari-kerja/internal/repository"
	"server-cari-kerja/internal/service"
)

func Register(app *fiber.App) {
	app.Get("/health", func(ctx fiber.Ctx) error {
		return ctx.JSON(fiber.Map{
			"status": "ok",
		})
	})

	userRepo := repository.NewInMemoryUserRepository()
	userService := service.NewUserService(userRepo)
	userController := controller.NewUserController(userService)

	app.Get("/users", userController.ListUsers)
}
