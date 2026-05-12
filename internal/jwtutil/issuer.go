package jwtutil

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"server-cari-kerja/internal/model"
)

// LocalsKey dipakai fiber.Ctx.Locals untuk menyimpan *Claims setelah middleware.
const LocalsKey = "jwt_claims"

// Claims isi token akses (HS256).
type Claims struct {
	UserID       string `json:"uid"`
	UUID         string `json:"uuid"`
	Email        string `json:"email"`
	Role         string `json:"role"`
	TokenVersion int    `json:"tv"`
	jwt.RegisteredClaims
}

// Issuer menandatangani dan memverifikasi JWT.
type Issuer struct {
	secret []byte
	ttl    time.Duration
}

func NewIssuer(secret string, ttl time.Duration) *Issuer {
	return &Issuer{secret: []byte(secret), ttl: ttl}
}

// TTL mengembalikan masa berlaku token yang dipakai saat Sign.
func (i *Issuer) TTL() time.Duration {
	return i.ttl
}

// Sign membuat access token untuk user yang sudah lolos autentikasi.
func (i *Issuer) Sign(user model.User) (string, error) {
	now := time.Now()
	claims := Claims{
		UserID:       user.ID,
		UUID:         user.UUID,
		Email:        user.Email,
		Role:         user.Role,
		TokenVersion: user.TokenVersion,
		RegisteredClaims: jwt.RegisteredClaims{
			Subject:   user.UUID,
			IssuedAt:  jwt.NewNumericDate(now),
			ExpiresAt: jwt.NewNumericDate(now.Add(i.ttl)),
		},
	}
	t := jwt.NewWithClaims(jwt.SigningMethodHS256, &claims)
	return t.SignedString(i.secret)
}

// Parse memverifikasi token string dan mengembalikan claims.
func (i *Issuer) Parse(tokenString string) (*Claims, error) {
	t, err := jwt.ParseWithClaims(tokenString, &Claims{}, func(t *jwt.Token) (any, error) {
		if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
			return nil, fmt.Errorf("metode tanda tangan tak didukung")
		}
		return i.secret, nil
	})
	if err != nil {
		return nil, err
	}
	claims, ok := t.Claims.(*Claims)
	if !ok || !t.Valid {
		return nil, fmt.Errorf("token tidak valid")
	}
	return claims, nil
}
