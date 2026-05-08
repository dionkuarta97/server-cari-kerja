package controller

import (
	"github.com/gofiber/fiber/v3"
	"server-cari-kerja/internal/service"
)

type UserController struct {
	userService service.UserService
}

func NewUserController(userService service.UserService) *UserController {
	return &UserController{userService: userService}
}

func (c *UserController) ListUsers(ctx fiber.Ctx) error {
	users := c.userService.GetAllUsers()
	return ctx.JSON(fiber.Map{
		"data": users,
	})
}
