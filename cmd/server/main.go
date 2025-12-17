package main

import (
	"context"
	"log"
	"net/url"
	"os"
	"strings"

	"github.com/gofiber/fiber/v2"
	"github.com/jackc/pgx/v5/pgxpool"
	"go.uber.org/zap"

	"ainyx.com/config"
	"ainyx.com/internal/handler"
	"ainyx.com/internal/logger"
	"ainyx.com/internal/middleware"
	"ainyx.com/internal/repository"
	"ainyx.com/internal/routes"
)

func main() {
	cfg, err := config.Load()
	if err != nil {
		log.Fatal(err)
	}

	logg := logger.New()
	defer logg.Sync()

	if err := ensureDatabaseExists(cfg.DBURL); err != nil {
		log.Fatal("ensure database failed:", err)
	}

	db, err := pgxpool.New(context.Background(), cfg.DBURL)
	if err != nil {
		log.Fatal("DB connection failed:", err)
	}

	if err := applyMigration(db, "db/migrations/001_create_users.sql"); err != nil {
		log.Fatal("migration failed:", err)
	}

	repo := repository.New(db)
	h := handler.New(repo, logg)

	app := fiber.New()
	app.Use(middleware.RequestID())
	app.Use(middleware.Logger(logg))

	routes.Register(app, h)

	logg.Info("server started", zap.String("port", cfg.AppPort))
	log.Fatal(app.Listen(":" + cfg.AppPort))
}

func applyMigration(pool *pgxpool.Pool, path string) error {
	sqlBytes, err := os.ReadFile(path)
	if err != nil {
		return err
	}
	_, err = pool.Exec(context.Background(), string(sqlBytes))
	return err
}

func ensureDatabaseExists(dbURL string) error {
	u, err := url.Parse(dbURL)
	if err != nil {
		return err
	}
	targetDB := strings.TrimPrefix(u.Path, "/")
	if targetDB == "" {
		return nil
	}
	adminURL := *u
	adminURL.Path = "/postgres"

	adminPool, err := pgxpool.New(context.Background(), adminURL.String())
	if err != nil {
		return err
	}
	defer adminPool.Close()

	_, err = adminPool.Exec(context.Background(), "CREATE DATABASE \""+targetDB+"\"")
	if err != nil {
		if !strings.Contains(err.Error(), "42P04") && !strings.Contains(strings.ToLower(err.Error()), "already exists") {
			return err
		}
	}
	return nil
}
