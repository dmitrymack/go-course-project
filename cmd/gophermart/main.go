package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/dmitrymack/go-course-project.git/internal/config"
	"github.com/dmitrymack/go-course-project.git/internal/handler"
	"github.com/dmitrymack/go-course-project.git/internal/storage"
	"github.com/go-chi/chi/v5"
	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres"
	_ "github.com/golang-migrate/migrate/v4/source/file"
)

func main() {
	cfg := config.NewConfig()
	var postgres *storage.Postgres

	err := runMigrations(cfg.DSN)
	if err != nil {
		log.Printf("Migration failed: %v", err)
	}

	postgres, err = storage.NewPostgres(context.Background(), cfg.DSN)
	if err != nil {
		log.Fatal(err)
	}

	defer postgres.Close(context.Background())

	h := handler.NewHandler(postgres)
	r := chi.NewRouter()

	r.Get("/ping", h.PingDatabase)

	err = http.ListenAndServe(cfg.ServerAddress, r)

	if err != nil {
		log.Fatalf("failed to start server: %v", err)
	}
}

func runMigrations(dsn string) error {
	m, err := migrate.New(
		"file://migrations",
		dsn,
	)
	if err != nil {
		return err
	}

	defer m.Close()

	err = m.Up()
	if err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return err
	}

	return nil
}
