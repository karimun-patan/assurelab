package config

import (
	"errors"
	"flag"
	"os"
	"strconv"
	"time"
)

const Version = "1.0.0"

// ErrVersionRequested indicates the caller asked to display the version and exit.
var ErrVersionRequested = errors.New("version requested")

type Config struct {
	Port int
	Env  string
	DB   struct {
		DSN          string
		MaxOpenConns int
		MaxIdleConns int
		MaxIdleTime  time.Duration
	}
}

func getEnv(key, fallback string) string {
	if value, exists := os.LookupEnv(key); exists {
		return value
	}
	return fallback
}

func getEnvBool(key string, fallback bool) bool {
	value, exists := os.LookupEnv(key)
	if !exists || value == "" {
		return fallback
	}
	parsed, err := strconv.ParseBool(value)
	if err != nil {
		return fallback
	}
	return parsed
}

func Load() (*Config, error) {
	var cfg Config

	defaultPort := 4000
	if envPort := os.Getenv("PORT"); envPort != "" {
		if p, err := strconv.Atoi(envPort); err == nil && p > 0 {
			defaultPort = p
		}
	}
	flag.IntVar(&cfg.Port, "port", defaultPort, "API server port")

	flag.StringVar(&cfg.Env, "env", "development",
		"Environment (development|staging|production)")

	// -- Postgres
	flag.StringVar(
		&cfg.DB.DSN, "db-dsn",
		getEnv("POSTGRES_DSN", ""), "PostgreSQL DSN",
	)
	flag.IntVar(
		&cfg.DB.MaxOpenConns, "db-max-open-conns",
		25, "PostgreSQL max open connections",
	)
	flag.IntVar(
		&cfg.DB.MaxIdleConns, "db-max-idle-conns",
		25, "PostgreSQL max idle connections",
	)
	flag.DurationVar(
		&cfg.DB.MaxIdleTime, "db-max-idle-time",
		2*time.Minute, "PostgreSQL max connection idle time",
	)

	displayVersion := flag.Bool("version", false, "Display version and exit")

	flag.Parse()

	if *displayVersion {
		return nil, ErrVersionRequested
	}

	return &cfg, nil
}
