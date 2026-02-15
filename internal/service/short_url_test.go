package service

import (
	"context"
	"errors"
	"log"
	"testing"
	"url_shortener/internal"
	"url_shortener/internal/storage"
)

func TestValidateUrl(t *testing.T) {
	var ErrInvalidUrl = errors.New("invalid url")

	tests := []struct {
		name    string
		url     string
		wantErr bool
	}{
		{"wiki", "htps://www.wikipedia.org/", true},
		{"github", "//github.com/", true},
		{"godoc", "htt://pkg.go.dev/database/sql#Conn.QueryRowContext", true},
		{"godev", "https://", true},
		{"paypal", "https:/www.paypal.com/nl/webapps/mpp/send-money-online?locale.x=nl_NL", true},
		{"wiki", "https://www.wikipedia.org/", false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			isValid := validateUrl(tt.url)

			if tt.wantErr {
				if isValid == nil {
					t.Fatalf("IsValid for %s should be %v, but it is %v", tt.url, ErrInvalidUrl, isValid)
				}
				return
			}

			if isValid != nil {
				t.Fatalf("Is Valid for %s should be %v, but it is %v", tt.url, nil, isValid)
			}
		})
	}
}

func TestStoreAndGetShortUrl(t *testing.T) {
	ctx := context.Background()

	t.Setenv("DB_USER", "user")
	t.Setenv("PASSWORD", "use_short_url")
	t.Setenv("DATABASE_NAME", "urls")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("HOST", "localhost")
	t.Setenv("STORAGE_TYPE", "inmemory")
	t.Setenv("APP_PORT", ":8000")

	var urls = []struct {
		shortUrl string
		fullUrl  string
	}{
		{"", "https://www.wikipedia.org/"},
		{"", "https://github.com/"},
		{"", "https://pkg.go.dev/database/sql#Conn.QueryRowContext"},
		{"", "https://go.dev/"},
		{"", "https://www.paypal.com/nl/webapps/mpp/send-money-online?locale.x=nl_NL"},
	}

	configService := internal.NewConfigService()
	st, err := storage.NewStorage(configService.GetStorageType(), configService.GetDbConnectionUrl())
	if err != nil {
		t.Fatal("couldn't load storage due to: ", err)
	}

	defer func() {
		if err = st.Close(); err != nil {
			log.Printf("failed to close storage: %v", err)
		}
	}()

	svc := NewShortURLService(st)
	for i, url := range urls {
		urls[i].shortUrl, err = svc.StoreUrl(url.fullUrl, ctx)
		if err != nil {
			t.Fatalf("failed to store url %s: %v", url.fullUrl, err)
		}
	}

	for _, url := range urls {
		fullUrl, err := svc.GetUrl(url.shortUrl, ctx)
		if err != nil {
			t.Fatalf("failed to fetch url %s: %v", url.fullUrl, err)
		}
		if url.fullUrl != fullUrl {
			t.Fatalf("failed to fetch url expected: %s\ngot: %v", url.fullUrl, fullUrl)
		}
	}
}

func TestRepeatingStores(t *testing.T) {
	ctx := context.Background()

	t.Setenv("DB_USER", "user")
	t.Setenv("PASSWORD", "use_short_url")
	t.Setenv("DATABASE_NAME", "urls")
	t.Setenv("DB_PORT", "5433")
	t.Setenv("HOST", "localhost")
	t.Setenv("STORAGE_TYPE", "inmemory")
	t.Setenv("APP_PORT", ":8000")

	var urls = []struct {
		shortUrl string
		fullUrl  string
	}{
		{"", "https://www.wikipedia.org/"},
		{"", "https://github.com/"},
		{"", "https://pkg.go.dev/database/sql#Conn.QueryRowContext"},
		{"", "https://go.dev/"},
		{"", "https://www.paypal.com/nl/webapps/mpp/send-money-online?locale.x=nl_NL"},
	}

	configService := internal.NewConfigService()
	st, err := storage.NewStorage(configService.GetStorageType(), configService.GetDbConnectionUrl())
	if err != nil {
		t.Fatal("couldn't load storage due to: ", err)
	}

	defer func() {
		if err = st.Close(); err != nil {
			log.Printf("failed to close storage: %v", err)
		}
	}()

	svc := NewShortURLService(st)
	for i, url := range urls {
		urls[i].shortUrl, err = svc.StoreUrl(url.fullUrl, ctx)
		if err != nil {
			t.Fatalf("failed to store url %s: %v", url.fullUrl, err)
		}
	}

	shortUrl0, _ := svc.StoreUrl(urls[0].fullUrl, ctx)

	if svc.st.GetDbLength() != len(urls) {
		t.Fatalf("Duplicate insertion. Db length should be %d, but it is %d", len(urls), svc.st.GetDbLength())
	}

	if shortUrl0 != urls[0].shortUrl {
		t.Fatalf("short url expected to be %s, got %s", urls[0].shortUrl, shortUrl0)
	}

	shortUrl1, _ := svc.StoreUrl(urls[1].fullUrl, ctx)

	if svc.st.GetDbLength() != len(urls) {
		t.Fatalf("Duplicate insertion. Db length should be %d, but it is %d", len(urls), svc.st.GetDbLength())
	}

	if shortUrl1 != urls[1].shortUrl {
		t.Fatalf("short url expected to be %s, got %s", urls[0].shortUrl, shortUrl0)
	}
}
