package main

import (
	"fmt"
	"log"
	"os"
	"path/filepath"

	"coe-seating/backend/config"
	"coe-seating/backend/database"
)

func main() {
	command := "up"
	if len(os.Args) > 1 {
		command = os.Args[1]
	}

	cfg, err := config.Load()
	if err != nil {
		log.Fatalf("configuration error: %v", err)
	}
	dir := migrationDirectory()

	if command == "create" {
		if err := database.CreateDatabase(cfg); err != nil {
			log.Fatalf("create database: %v", err)
		}
		fmt.Printf("database %s is ready\n", cfg.DBName)
		return
	}

	db, err := database.Connect(cfg)
	if err != nil {
		log.Fatalf("database connection failed: %v", err)
	}

	switch command {
	case "up":
		err = database.Migrate(db, dir)
	case "down":
		err = database.Rollback(db, dir)
	case "reset":
		err = database.Reset(db, dir)
	default:
		log.Fatalf("unknown command %q (use create|up|down|reset)", command)
	}
	if err != nil {
		log.Fatalf("%s failed: %v", command, err)
	}
	fmt.Printf("migrate %s completed\n", command)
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
