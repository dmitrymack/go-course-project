package main

import (
	"context"
	"errors"
	"log"
	"net/http"

	"github.com/dmitrymack/go-course-project.git/internal/client"
	"github.com/dmitrymack/go-course-project.git/internal/config"
	"github.com/dmitrymack/go-course-project.git/internal/handler"
	"github.com/dmitrymack/go-course-project.git/internal/middleware"
	"github.com/dmitrymack/go-course-project.git/internal/service"
	"github.com/dmitrymack/go-course-project.git/internal/storage/DB"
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
		log.Fatal(err)
	}

	postgres, err = storage.NewPostgres(context.Background(), cfg.DSN)
	if err != nil {
		log.Fatal(err)
	}

	defer postgres.Close(context.Background())

	clientVar := client.NewClient(cfg.AccrualAddress)
	serviceVar := service.NewService(postgres, clientVar)

	go serviceVar.StartAccrualWorker(context.Background())

	h := handler.NewHandler(postgres, serviceVar)
	r := chi.NewRouter()

	r.Get("/ping", h.PingDatabase)

	r.Route("/api/user", func(r chi.Router) {
		r.Post("/login", h.Login)
		r.Post("/register", h.Register)

		r.Group(func(r chi.Router) {
			r.Use(middleware.AuthorizerHandler)
			r.Get("/orders", h.GetUserOrders)
			r.Post("/orders", h.LoadOrder)

			r.Get("/balance", h.GetUserBalance)
			r.Post("/balance/widhdraw", h.Withdraw)
			r.Get("/widhdrawals", h.GetUserWithdrawals)
		})
	})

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
