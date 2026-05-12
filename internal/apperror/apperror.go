package apperror

import (
	"errors"
	"net/http"

	"server-cari-kerja/internal/service"

	"github.com/gofiber/fiber/v3"
)

// Response bentuk JSON error API (konsisten di semua endpoint).
type Response struct {
	Message string `json:"message"`
	Status  int    `json:"status"`
}

// Map mengubah error domain / infrastruktur menjadi status HTTP + pesan publik.
// Error yang tidak dikenal tidak boleh menampilkan detail mentah ke client.
func Map(err error) (status int, body Response) {
	if err == nil {
		return http.StatusOK, Response{}
	}

	switch {
	case errors.Is(err, service.ErrInvalidCredentials):
		return http.StatusUnauthorized, Response{
			Message: service.ErrInvalidCredentials.Error(),
			Status:  http.StatusUnauthorized,
		}
	default:
		return http.StatusInternalServerError, Response{
			Message: "terjadi kesalahan pada server",
			Status:  http.StatusInternalServerError,
		}
	}
}

// Respond mengirim JSON error sesuai hasil Map(err).
func Respond(ctx fiber.Ctx, err error) error {
	status, body := Map(err)
	return ctx.Status(status).JSON(body)
}

// BadRequest untuk error validasi / body di boundary HTTP (bukan dari service).
func BadRequest(ctx fiber.Ctx, message string) error {
	return ctx.Status(http.StatusBadRequest).JSON(Response{Message: message, Status: http.StatusBadRequest})
}

// Unauthorized untuk middleware / batas akses (401).
func Unauthorized(ctx fiber.Ctx, message string) error {
	return ctx.Status(http.StatusUnauthorized).JSON(Response{Message: message, Status: http.StatusUnauthorized})
}
