package main

import (
	"errors"
	"fmt"
	"os"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	"github.com/spf13/viper"
)

func main() {
	// Load config
	if err := loadConfig(); err != nil {
		fmt.Fprintf(os.Stderr, "Failed to load config: %v\n", err)
		os.Exit(1)
	}

	// Get database URL
	dbURL := viper.GetString("DATABASE_URL")
	if dbURL == "" {
		fmt.Fprintf(os.Stderr, "DATABASE_URL not set\n")
		os.Exit(1)
	}

	// Get command
	if len(os.Args) < 2 {
		printUsage()
		os.Exit(1)
	}
	command := os.Args[1]

	// Get absolute path to migrations directory
	migrationsPath := "file://migrations"
	if wd, err := os.Getwd(); err == nil {
		migrationsPath = fmt.Sprintf("file://%s/migrations", wd)
	}

	// Create migrate instance
	m, err := migrate.New(
		migrationsPath,
		dbURL,
	)
	if err != nil {
		fmt.Fprintf(os.Stderr, "Failed to create migrate instance: %v\n", err)
		fmt.Fprintf(os.Stderr, "Database URL: %s\n", dbURL)
		fmt.Fprintf(os.Stderr, "Migrations path: %s\n", migrationsPath)
		os.Exit(1)
	}
	defer m.Close()

	// Execute command
	switch command {
	case "up":
		if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			fmt.Fprintf(os.Stderr, "Failed to run migrations: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Migrations completed successfully")

	case "down":
		if err := m.Steps(-1); err != nil && !errors.Is(err, migrate.ErrNoChange) {
			fmt.Fprintf(os.Stderr, "Failed to rollback migration: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ Rollback completed successfully")

	case "force":
		if len(os.Args) < 3 {
			fmt.Fprintf(os.Stderr, "Usage: migrate force <version>\n")
			os.Exit(1)
		}
		version := os.Args[2]
		var v int
		if _, err := fmt.Sscanf(version, "%d", &v); err != nil {
			fmt.Fprintf(os.Stderr, "Invalid version: %s\n", version)
			os.Exit(1)
		}
		if err := m.Force(v); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to force version: %v\n", err)
			os.Exit(1)
		}
		fmt.Printf("✅ Forced version to %d\n", v)

	case "version":
		version, dirty, err := m.Version()
		if err != nil {
			fmt.Fprintf(os.Stderr, "Failed to get version: %v\n", err)
			os.Exit(1)
		}
		status := "clean"
		if dirty {
			status = "dirty"
		}
		fmt.Printf("Current version: %d (%s)\n", version, status)

	case "drop":
		fmt.Print("⚠️  WARNING: This will drop all tables. Are you sure? (yes/no): ")
		var confirm string
		fmt.Scanln(&confirm)
		if confirm != "yes" {
			fmt.Println("Aborted")
			os.Exit(0)
		}
		if err := m.Drop(); err != nil {
			fmt.Fprintf(os.Stderr, "Failed to drop tables: %v\n", err)
			os.Exit(1)
		}
		fmt.Println("✅ All tables dropped")

	default:
		fmt.Fprintf(os.Stderr, "Unknown command: %s\n", command)
		printUsage()
		os.Exit(1)
	}
}

func loadConfig() error {
	viper.SetConfigName(".env")
	viper.SetConfigType("env")
	viper.AddConfigPath(".")
	viper.AddConfigPath("./configs")
	viper.AutomaticEnv()

	// Config file is optional
	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); !ok {
			return err
		}
	}

	return nil
}

func printUsage() {
	fmt.Println("ChainFlow-v2 SystemManager Migration Tool")
	fmt.Println("")
	fmt.Println("Usage:")
	fmt.Println("  migrate up              Run all pending migrations")
	fmt.Println("  migrate down            Rollback the last migration")
	fmt.Println("  migrate force <version> Force set version (use with caution)")
	fmt.Println("  migrate version         Show current migration version")
	fmt.Println("  migrate drop            Drop all tables (requires confirmation)")
	fmt.Println("")
	fmt.Println("Environment Variables:")
	fmt.Println("  DATABASE_URL            PostgreSQL connection string (required)")
	fmt.Println("")
}
