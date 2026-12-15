package configs

import (
	"os"
	"strconv"
	"strings"
	"time"
)

type Config struct {
	Port           string
	DatabaseURL    string
	JWTSecret      string
	FileStorageDir string
	SeedDemo       bool
	OllamaURL      string
	OllamaModel    string
	AccessTTL      time.Duration
	RefreshTTL     time.Duration
}

func Load() Config {
	c := Config{
		Port:           env("PORT", "8081"),
		DatabaseURL:    env("DATABASE_URL", "postgres://gastos:gastos@localhost:5434/gastos?sslmode=disable"),
		JWTSecret:      env("JWT_SECRET", "dev-secret-cambiar-en-produccion-0123456789"),
		FileStorageDir: env("FILE_STORAGE_DIR", "./data/files"),
		SeedDemo:       strings.EqualFold(env("SEED_DEMO", "false"), "true"),
		OllamaURL:      strings.TrimRight(env("OLLAMA_URL", "http://host.docker.internal:11434"), "/"),
		OllamaModel:    env("OLLAMA_MODEL", "qwen3.5:4b"),
		AccessTTL:      time.Duration(envInt("ACCESS_TTL_MINUTES", 60)) * time.Minute,
		RefreshTTL:     time.Duration(envInt("REFRESH_TTL_DAYS", 30)) * 24 * time.Hour,
	}
	return c
}
func env(k, d string) string {
	if v := strings.TrimSpace(os.Getenv(k)); v != "" {
		return v
	}
	return d
}
func envInt(k string, d int) int {
	if v, err := strconv.Atoi(os.Getenv(k)); err == nil && v > 0 {
		return v
	}
	return d
}
