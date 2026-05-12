package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	"golang.org/x/crypto/bcrypt"

	"server-cari-kerja/internal/config"
	"server-cari-kerja/internal/database"
)

func main() {
	_ = godotenv.Load()

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("config: %v", err)
	}

	raw := os.Getenv("SUPERADMIN_PASSWORD")
	if raw == "" {
		log.Fatal("SUPERADMIN_PASSWORD wajib di-set di .env untuk menjalankan seeder")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(raw), bcrypt.DefaultCost)
	if err != nil {
		log.Fatalf("bcrypt: %v", err)
	}

	email := getenv("SUPERADMIN_EMAIL", "superadmin@localhost")
	name := getenv("SUPERADMIN_NAME", "Super Admin")

	db, err := database.NewPostgres(cfg)
	if err != nil {
		log.Fatalf("database: %v", err)
	}
	defer func() { _ = db.Close() }()

	const q = `
INSERT INTO users (name, email, password, role)
VALUES ($1, $2, $3, 'super_admin')
ON CONFLICT (email) DO UPDATE SET
	password = EXCLUDED.password,
	role = EXCLUDED.role,
	name = EXCLUDED.name,
	updated_at = CURRENT_TIMESTAMP
`
	if _, err := db.Exec(q, name, email, string(hash)); err != nil {
		log.Fatalf("seed: %v", err)
	}

	log.Printf("seeder selesai: super_admin %s", email)
}

func getenv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}
