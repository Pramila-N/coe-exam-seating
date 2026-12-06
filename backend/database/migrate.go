package database

import (
	"fmt"
	"os"
	"path/filepath"
	"sort"
	"strings"

	"coe-seating/backend/config"

	"gorm.io/driver/mysql"
	"gorm.io/gorm"
)

// CreateDatabase creates the schema configured in DB_NAME if it does not exist.
// It connects to the server without selecting a schema first.
func CreateDatabase(cfg *config.Config) error {
	db, err := gorm.Open(mysql.Open(cfg.ServerDSN()), &gorm.Config{})
	if err != nil {
		return fmt.Errorf("connect to MySQL server: %w", err)
	}
	sqlDB, err := db.DB()
	if err != nil {
		return err
	}
	defer sqlDB.Close()

	// DB_NAME is validated by the operator; escape backticks defensively.
	name := strings.ReplaceAll(cfg.DBName, "`", "``")
	if err := db.Exec(fmt.Sprintf(
		"CREATE DATABASE IF NOT EXISTS `%s` CHARACTER SET utf8mb4 COLLATE utf8mb4_unicode_ci", name,
	)).Error; err != nil {
		return fmt.Errorf("create database %s: %w", cfg.DBName, err)
	}
	return nil
}

// Migrate applies every *.up.sql file in lexical order and records it in
// schema_migrations. MySQL DDL statements commit implicitly, so each file is
// written to be safe to re-run where practical (CREATE TABLE IF NOT EXISTS).
func Migrate(db *gorm.DB, dir string) error {
	if err := ensureMigrationTable(db); err != nil {
		return err
	}

	applied, err := appliedVersions(db)
	if err != nil {
		return err
	}

	files, err := migrationFiles(dir, ".up.sql")
	if err != nil {
		return err
	}
	for _, file := range files {
		version := strings.TrimSuffix(filepath.Base(file), ".up.sql")
		if applied[version] {
			continue
		}
		content, err := os.ReadFile(file)
		if err != nil {
			return fmt.Errorf("read %s: %w", file, err)
		}
		if strings.TrimSpace(string(content)) == "" {
			continue
		}
		if err := db.Exec(string(content)).Error; err != nil {
			return fmt.Errorf("apply migration %s: %w", version, err)
		}
		if err := db.Exec(
			"INSERT INTO schema_migrations (version) VALUES (?)", version,
		).Error; err != nil {
			return fmt.Errorf("record migration %s: %w", version, err)
		}
		fmt.Printf("applied migration %s\n", version)
	}
	return nil
}

// Rollback reverts the most recently applied migration.
func Rollback(db *gorm.DB, dir string) error {
	if err := ensureMigrationTable(db); err != nil {
		return err
	}
	var last string
	if err := db.Raw("SELECT version FROM schema_migrations ORDER BY version DESC LIMIT 1").Scan(&last).Error; err != nil {
		return err
	}
	if last == "" {
		fmt.Println("no migrations to roll back")
		return nil
	}
	return rollbackVersion(db, dir, last)
}

// Reset rolls back every applied migration in reverse order.
func Reset(db *gorm.DB, dir string) error {
	if err := ensureMigrationTable(db); err != nil {
		return err
	}
	var versions []string
	if err := db.Raw("SELECT version FROM schema_migrations ORDER BY version DESC").Scan(&versions).Error; err != nil {
		return err
	}
	for _, version := range versions {
		if err := rollbackVersion(db, dir, version); err != nil {
			return err
		}
	}
	return nil
}

func rollbackVersion(db *gorm.DB, dir, version string) error {
	path := filepath.Join(dir, version+".down.sql")
	content, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("read rollback %s: %w", path, err)
	}
	if err := db.Exec(string(content)).Error; err != nil {
		return fmt.Errorf("rollback %s: %w", version, err)
	}
	if err := db.Exec("DELETE FROM schema_migrations WHERE version = ?", version).Error; err != nil {
		return err
	}
	fmt.Printf("rolled back migration %s\n", version)
	return nil
}

func ensureMigrationTable(db *gorm.DB) error {
	return db.Exec(`
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version VARCHAR(255) NOT NULL,
			applied_at DATETIME(3) NOT NULL DEFAULT CURRENT_TIMESTAMP(3),
			PRIMARY KEY (version)
		) ENGINE=InnoDB DEFAULT CHARSET=utf8mb4 COLLATE=utf8mb4_unicode_ci
	`).Error
}

func appliedVersions(db *gorm.DB) (map[string]bool, error) {
	var versions []string
	if err := db.Raw("SELECT version FROM schema_migrations").Scan(&versions).Error; err != nil {
		return nil, err
	}
	result := make(map[string]bool, len(versions))
	for _, v := range versions {
		result[v] = true
	}
	return result, nil
}

func migrationFiles(dir, suffix string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, fmt.Errorf("read migrations directory %s: %w", dir, err)
	}
	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), suffix) {
			files = append(files, filepath.Join(dir, entry.Name()))
		}
	}
	sort.Strings(files)
	return files, nil
}
