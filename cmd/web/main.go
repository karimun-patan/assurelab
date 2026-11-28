package main

import (
	"errors"
	"fmt"
	"log/slog"
	"os"
	"time"

	"github.com/alexedwards/scs/pgxstore"
	"github.com/alexedwards/scs/v2"
	"ukiran.com/assurelab/internal/config"
	"ukiran.com/assurelab/internal/logger"
	"ukiran.com/assurelab/internal/models"
)

type application struct {
	models         models.Models
	config         *config.Config
	logger         *slog.Logger
	sessionManager *scs.SessionManager
	debugMode      bool
}

func main() {
	logger := logger.NewLogger()
	if err := run(logger); err != nil {
		if errors.Is(err, config.ErrVersionRequested) {
			fmt.Printf("Version:\t%s\n", config.Version)
			os.Exit(0)
		}
		logger.Error("fatal application error", "error", err)
		os.Exit(1)
	}
}

func run(logger *slog.Logger) error {
	cfg, err := config.Load()
	if err != nil {
		if errors.Is(err, config.ErrVersionRequested) {
			return err
		}
		return fmt.Errorf("config error: %w", err)
	}

	db, err := openDB(cfg)
	if err != nil {
		return fmt.Errorf("unable to connect to postgres database: %w", err)
	}
	defer db.Close()
	logger.Info("postgres database connection pool established")

	sessionManager := scs.New()
	sessionManager.Store = pgxstore.New(db)
	sessionManager.Lifetime = 12 * time.Hour

	app := &application{
		debugMode: cfg.Env == "development",
		config:    cfg,
		models: models.NewModels( // TODO: refactor
			db,
			getEnv("CERT_HMAC_SECRET", "dev-hackathon-secret-change-me"),
		),
		logger:         logger,
		sessionManager: sessionManager,
	}

	logger.Info("starting server", "port", cfg.Port, "env", cfg.Env)

	if err := app.serve(); err != nil {
		return fmt.Errorf("server error: %w", err)
	}

	logger.Info("application shutdown complete")
	return nil
}
