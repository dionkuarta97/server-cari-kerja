package controller

import (
	"net/http"

	"github.com/gofiber/fiber/v3"
	"server-cari-kerja/internal/apperror"
	"server-cari-kerja/internal/jwtutil"
	"server-cari-kerja/internal/service"
)

type UserController struct {
	userService service.UserService
	jwt         *jwtutil.Issuer
}

func NewUserController(userService service.UserService, jwtIssuer *jwtutil.Issuer) *UserController {
	return &UserController{userService: userService, jwt: jwtIssuer}
}

func (c *UserController) ListUsers(ctx fiber.Ctx) error {
	users, err := c.userService.GetAllUsers()
	if err != nil {
		return apperror.Respond(ctx, err)
	}
	return ctx.JSON(fiber.Map{
		"data": users,
	})
}

func (c *UserController) LoginAdmin(ctx fiber.Ctx) error {
	var loginRequest struct {
		Email    string `json:"email"`
		Password string `json:"password"`
	}
	if err := ctx.Bind().Body(&loginRequest); err != nil {
		return apperror.BadRequest(ctx, "format body tidak valid")
	}

	user, err := c.userService.LoginAdmin(loginRequest.Email, loginRequest.Password)
	if err != nil {
		return apperror.Respond(ctx, err)
	}

	token, err := c.jwt.Sign(user)
	if err != nil {
		return apperror.Respond(ctx, err)
	}

	return ctx.Status(http.StatusOK).JSON(fiber.Map{
		"message":        "login admin berhasil",
		"data":           user,
		"access_token":   token,
		"token_type":     "Bearer",
		"expires_in_sec": int(c.jwt.TTL().Seconds()),
	})
}
