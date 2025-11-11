package repository

import (
	"car-pooling-go/pkg/logger"
	"embed"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
	"github.com/pressly/goose/v3"
)

//go:embed migrations/*.sql
var embedMigrations embed.FS

// Migrate applies database migrations using goose.
// It sets the base filesystem for migrations, configures the logger,
// and applies the migrations to the provided database connection pool.
// If any error occurs during migration, it logs the error and exits the application.
func Migrate(dbpool *pgxpool.Pool, logger logger.Logger) {
	goose.SetBaseFS(embedMigrations)
	goose.SetLogger(logger)

	if err := goose.SetDialect(string(goose.DialectPostgres)); err != nil {
		logger.Fatal(err)
	}

	db := stdlib.OpenDBFromPool(dbpool)
	if err := goose.Up(db, "migrations"); err != nil {
		logger.Fatal(err)
	}
	if err := db.Close(); err != nil {
		logger.Fatal(err)
	}
	logger.Infof("Database migrations applied successfully")
}
