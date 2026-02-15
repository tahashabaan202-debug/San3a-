package database

import (
	"fmt"
	"san3a/internal/config"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/source/file"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
)

func MigrateDatabase(cfg *config.Config) error {
	// create migration instance
	m, err := migrate.New(
		fmt.Sprintf("file://%s", "./internal/infrastructure/database/migrations"),
		fmt.Sprintf("postgres://%s:%s@%s:%s/%s?sslmode=disable",
			cfg.DB.User, cfg.DB.Password, cfg.DB.Host, cfg.DB.Port, cfg.DB.Name),
	)
	if err != nil {
		return fmt.Errorf("failed to create migration instance: %w", err)
	}

	// run migrations
	if err := m.Up(); err != nil && err != migrate.ErrNoChange {
		return fmt.Errorf("failed to run migrations: %w", err)
	}

	// log success message
	fmt.Println("Database migrated successfully")

	// return nil if everything is successful
	return nil

}
