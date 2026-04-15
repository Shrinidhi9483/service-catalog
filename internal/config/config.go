package config

import (
	"fmt"
	"os"
	"strconv"
)

// Config holds all application configuration.
type Config struct {
	Server   ServerConfig
	Database DatabaseConfig
	Redis    RedisConfig
	JWT      JWTConfig
}

type ServerConfig struct {
	HTTPPort string
}

type DatabaseConfig struct {
	Host     string
	Port     string
	User     string
	Password string
	DBName   string
	SSLMode  string
}

// JWTConfig holds per-role signing secrets that must match Kong consumer jwt_secrets.
type JWTConfig struct {
	AdminSecret  string
	EditorSecret string
	ViewerSecret string
}

// SecretForRole returns the signing secret for the given role.
func (c JWTConfig) SecretForRole(role string) string {
	switch role {
	case "admin":
		return c.AdminSecret
	case "editor":
		return c.EditorSecret
	case "viewer":
		return c.ViewerSecret
	default:
		return ""
	}
}

type RedisConfig struct {
	Addr     string
	Password string
	DB       int
}

// Load reads configuration from environment variables with sensible defaults.
// Used for the main HTTP server — requires all secrets to be set for production security.
func Load() *Config {
	return &Config{
		Server: ServerConfig{
			HTTPPort: getEnv("HTTP_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: requireEnv("DB_PASSWORD"),
			DBName:   getEnv("DB_NAME", "service_catalog"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			AdminSecret:  requireEnv("KONG_JWT_SECRET_ADMIN"),
			EditorSecret: requireEnv("KONG_JWT_SECRET_EDITOR"),
			ViewerSecret: requireEnv("KONG_JWT_SECRET_VIEWER"),
		},
	}
}

// LoadForSeed reads configuration for seed/CLI commands.
// Uses optional DB password for local dev (allows running without Docker env vars).
// JWT secrets are optional since seed commands don't authenticate users.
func LoadForSeed() *Config {
	return &Config{
		Server: ServerConfig{
			HTTPPort: getEnv("HTTP_PORT", "8080"),
		},
		Database: DatabaseConfig{
			Host:     getEnv("DB_HOST", "localhost"),
			Port:     getEnv("DB_PORT", "5432"),
			User:     getEnv("DB_USER", "postgres"),
			Password: getEnv("DB_PASSWORD", "postgres"), // Default for local dev
			DBName:   getEnv("DB_NAME", "service_catalog"),
			SSLMode:  getEnv("DB_SSLMODE", "disable"),
		},
		Redis: RedisConfig{
			Addr:     getEnv("REDIS_ADDR", "localhost:6379"),
			Password: getEnv("REDIS_PASSWORD", ""),
			DB:       getEnvInt("REDIS_DB", 0),
		},
		JWT: JWTConfig{
			AdminSecret:  getEnv("KONG_JWT_SECRET_ADMIN", "dev-admin-secret"),
			EditorSecret: getEnv("KONG_JWT_SECRET_EDITOR", "dev-editor-secret"),
			ViewerSecret: getEnv("KONG_JWT_SECRET_VIEWER", "dev-viewer-secret"),
		},
	}
}

func getEnv(key, fallback string) string {
	if v := os.Getenv(key); v != "" {
		return v
	}
	return fallback
}

func getEnvInt(key string, fallback int) int {
	if v := os.Getenv(key); v != "" {
		if i, err := strconv.Atoi(v); err == nil {
			return i
		}
	}
	return fallback
}

// requireEnv returns the value of an environment variable or panics if it is not set.
func requireEnv(key string) string {
	v := os.Getenv(key)
	if v == "" {
		panic(fmt.Sprintf("required environment variable %s is not set", key))
	}
	return v
}
