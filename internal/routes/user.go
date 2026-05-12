package routes

import (
	"database/sql"

	"github.com/gofiber/fiber/v3"
	"server-cari-kerja/internal/controller"
	"server-cari-kerja/internal/jwtutil"
	"server-cari-kerja/internal/middleware"
	"server-cari-kerja/internal/repository"
	"server-cari-kerja/internal/service"
)

// RegisterUserRoutes mendaftarkan endpoint yang berhubungan dengan user.
func RegisterUserRoutes(app *fiber.App, db *sql.DB, issuer *jwtutil.Issuer) {
	userRepo := repository.NewUserRepository(db)
	userService := service.NewUserService(userRepo)
	userController := controller.NewUserController(userService, issuer)

	app.Post("/users/admin/login", userController.LoginAdmin)
	app.Get("/users", middleware.RequireJWT(issuer, userRepo), middleware.RequireSuperAdmin(), userController.ListUsers)
}
