package middleware

import (
	"database/sql"
	"errors"
	"strings"

	"server-cari-kerja/internal/apperror"
	"server-cari-kerja/internal/jwtutil"
	"server-cari-kerja/internal/repository"

	"github.com/gofiber/fiber/v3"
)

// RequireJWT memastikan header Authorization: Bearer <token> ada dan valid.
func RequireJWT(issuer *jwtutil.Issuer, userRepo repository.UserRepository) fiber.Handler {
	return func(ctx fiber.Ctx) error {
		auth := ctx.Get("Authorization")
		parts := strings.SplitN(auth, " ", 2)
		if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") {
			return apperror.Unauthorized(ctx, "token diperlukan")
		}
		token := strings.TrimSpace(parts[1])
		if token == "" {
			return apperror.Unauthorized(ctx, "token diperlukan")
		}

		claims, err := issuer.Parse(token)
		if err != nil {
			return apperror.Unauthorized(ctx, "token tidak valid atau kedaluwarsa")
		}

		user, err := userRepo.FindByUUID(claims.UUID)
		if err != nil {
			if errors.Is(err, sql.ErrNoRows) {
				return apperror.Unauthorized(ctx, "user tidak ditemukan")
			}
			return apperror.Unauthorized(ctx, "token tidak valid")
		}
		if user.DeletedAt != nil {
			return apperror.Unauthorized(ctx, "akun sudah tidak aktif")
		}
		if user.TokenVersion != claims.TokenVersion {
			return apperror.Unauthorized(ctx, "token sudah tidak berlaku")
		}
		ctx.Locals(jwtutil.LocalsKey, claims)
		return ctx.Next()
	}
}

// RequireSuperAdmin memastikan claims JWT ada dan role user super_admin.
func RequireSuperAdmin() fiber.Handler {
	return func(ctx fiber.Ctx) error {
		claims, ok := jwtutil.ClaimsFromCtx(ctx)
		if !ok {
			return apperror.Unauthorized(ctx, "token tidak ditemukan di konteks")
		}
		if claims.Role != "super_admin" {
			return apperror.Unauthorized(ctx, "akses ditolak: khusus super admin")
		}
		return ctx.Next()
	}
}
