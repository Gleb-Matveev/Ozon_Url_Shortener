package internal

import (
	"testing"
	"url_shortener/internal/storage"
)

func TestConfigService(t *testing.T) {
	urlString := "postgresql://user:use_short_url@localhost:5433/urls"

	t.Setenv("DB_USER", "user")
	t.Setenv("PASSWORD", "use_short_url")
	t.Setenv("DATABASE_NAME", "urls")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("HOST", "localhost")
	t.Setenv("STORAGE_TYPE", "inmemory")
	t.Setenv("APP_PORT", ":8000")

	cfg := NewConfigService()
	if cfg.GetDbConnectionUrl() != urlString {
		t.Fatalf("Expected url to be: %v, got %v", urlString, cfg.GetDbConnectionUrl())
	}

	if cfg.GetStorageType() != storage.InMemory {
		t.Fatalf("unexpected storage: %v", cfg.GetStorageType())
	}
}
