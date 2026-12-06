package main

import (
	"log"
	"os"
	"path/filepath"

	"coe-seating/backend/config"
	"coe-seating/backend/database"
	"coe-seating/backend/seed"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	dir := migrationDirectory()
	if err := database.Migrate(db, dir); err != nil {
		log.Fatalf("migration error: %v", err)
	}
	if err := seed.Run(db); err != nil {
		log.Fatalf("seed error: %v", err)
	}
	log.Println("development seed completed")
}

func migrationDirectory() string {
	candidates := []string{"migrations", filepath.Join("backend", "migrations")}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "migrations"
}
