package jwtutil

import "github.com/gofiber/fiber/v3"

// ClaimsFromCtx mengambil claims JWT yang diset middleware RequireJWT.
func ClaimsFromCtx(ctx fiber.Ctx) (*Claims, bool) {
	v := ctx.Locals(LocalsKey)
	if v == nil {
		return nil, false
	}
	c, ok := v.(*Claims)
	return c, ok
}
