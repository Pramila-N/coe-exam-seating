package main

import (
	"log"
	"net/http"
	"os"
	"path/filepath"
	"time"

	"coe-seating/backend/config"
	"coe-seating/backend/database"
	"coe-seating/backend/routes"

	"github.com/gin-gonic/gin"
	"github.com/gin-gonic/gin/binding"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database error: %v", err)
	}

	migrationsDir := migrationDirectory()
	if err := database.Migrate(db, migrationsDir); err != nil {
		log.Fatalf("migration error: %v", err)
	}
	if err := database.SeedIfEmpty(db); err != nil {
		log.Printf("seed warning: %v", err)
	}

	// Reject unexpected JSON properties. This prevents clients from smuggling
	// fields such as user_id, status or exam_status into request bodies.
	binding.EnableDecoderDisallowUnknownFields = true

	if cfg.AppEnv == "production" {
		gin.SetMode(gin.ReleaseMode)
	}
	router := routes.New(cfg, db)

	server := &http.Server{
		Addr:              ":" + cfg.Port,
		Handler:           router,
		ReadHeaderTimeout: 10 * time.Second,
		ReadTimeout:       30 * time.Second,
		WriteTimeout:      30 * time.Second,
		IdleTimeout:       90 * time.Second,
	}

	log.Printf("CoE seating API listening on http://localhost:%s (env=%s)", cfg.Port, cfg.AppEnv)
	if err := server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
		log.Fatalf("server error: %v", err)
	}
}

// migrationDirectory supports running from backend/ (normal) or the repo root.
func migrationDirectory() string {
	candidates := []string{"migrations", filepath.Join("backend", "migrations")}
	for _, candidate := range candidates {
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
	}
	return "migrations"
}
