// Package config loads typed configuration from environment variables.
// Add fields your app needs; the server + database fields are the minimum floor.
package config

import (
	"os"
	"strconv"
	"time"
)

type Config struct {
	AppName    string // also the `service` field of every log line
	Env        string // local | dev | staging | prod: the `env` log field; local gets the console encoder
	LogLevel   string // debug | info | warn | error
	ServerAddr string

	HTTPReadTimeout     time.Duration
	HTTPWriteTimeout    time.Duration
	HTTPIdleTimeout     time.Duration
	HTTPShutdownTimeout time.Duration // how long in-flight requests may finish after SIGTERM
	HTTPBodyLimit       int           // bytes; a larger request body is a 413. Raise it above the largest upload

	DBHost     string
	DBPort     string
	DBUser     string
	DBPassword string
	DBName     string
	DBSSLMode  string // Postgres only (db_postgres.go); MySQL ignores it

	DBMaxOpenConns    int
	DBMaxIdleConns    int // MySQL only
	DBConnMaxLifetime time.Duration
	DBDialTimeout     time.Duration // connect and startup ping
	DBIOTimeout       time.Duration // MySQL: each read and write; Postgres: the longest a statement may run

	CORSAllowOrigins string // comma-separated origins of the SPA; production sets the real one
}

func Load() *Config {
	return &Config{
		AppName:    getEnv("APP_NAME", "backend"),
		Env:        getEnv("APP_ENV", "local"),
		LogLevel:   getEnv("LOG_LEVEL", "info"),
		ServerAddr: getEnv("SERVER_ADDR", ":8080"),

		HTTPReadTimeout:     seconds("HTTP_READ_TIMEOUT_SEC", 10),
		HTTPWriteTimeout:    seconds("HTTP_WRITE_TIMEOUT_SEC", 30),
		HTTPIdleTimeout:     seconds("HTTP_IDLE_TIMEOUT_SEC", 60),
		HTTPShutdownTimeout: seconds("HTTP_SHUTDOWN_TIMEOUT_SEC", 15),
		HTTPBodyLimit:       getEnvInt("HTTP_BODY_LIMIT_MB", 4) << 20,

		DBHost:     getEnv("DB_HOST", "127.0.0.1"),
		DBPort:     getEnv("DB_PORT", "3306"), // scaffold-be.sh writes 5432 and postgres for a Postgres project
		DBUser:     getEnv("DB_USER", "root"),
		DBPassword: getEnv("DB_PASSWORD", ""),
		DBName:     getEnv("DB_NAME", "app"),
		DBSSLMode:  getEnv("DB_SSLMODE", "disable"),

		DBMaxOpenConns:    getEnvInt("DB_MAX_OPEN_CONNS", 25),
		DBMaxIdleConns:    getEnvInt("DB_MAX_IDLE_CONNS", 25),
		DBConnMaxLifetime: time.Duration(getEnvInt("DB_CONN_MAX_LIFETIME_MIN", 5)) * time.Minute,
		DBDialTimeout:     seconds("DB_DIAL_TIMEOUT_SEC", 5),
		DBIOTimeout:       seconds("DB_IO_TIMEOUT_SEC", 10),

		CORSAllowOrigins: getEnv("CORS_ALLOW_ORIGINS", "http://localhost:5173"), // Vite dev server
	}
}

func getEnv(key, fallback string) string {
	if v, ok := os.LookupEnv(key); ok && v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v, ok := os.LookupEnv(key); ok {
		if n, err := strconv.Atoi(v); err == nil {
			return n
		}
	}
	return fallback
}

func seconds(key string, fallback int) time.Duration {
	return time.Duration(getEnvInt(key, fallback)) * time.Second
}
