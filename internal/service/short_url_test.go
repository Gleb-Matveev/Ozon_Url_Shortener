package service

import (
	"context"
	"errors"
	"log"
	"testing"
	"url_shortener/internal"
	"url_shortener/internal/storage"

	"github.com/stretchr/testify/require"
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
				require.EqualError(t, ErrInvalidUrl, isValid.Error(), "validateUrl should fail")
				return
			}

			require.NoError(t, isValid, "validateUrl should succeed")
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
	require.NoError(t, err, "couldn't load storage due to: ", err)

	defer func() {
		if err = st.Close(); err != nil {
			log.Printf("failed to close storage: %v", err)
		}
	}()

	svc := NewShortURLService(st)
	for i, url := range urls {
		urls[i].shortUrl, err = svc.StoreUrl(url.fullUrl, ctx)
		require.NoError(t, err, "couldn't store short url")
	}

	for _, url := range urls {
		fullUrl, err := svc.GetUrl(url.shortUrl, ctx)
		require.NoError(t, err, "couldn't fetch short url")
		require.Equal(t, url.fullUrl, fullUrl, "url should match")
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
	require.NoError(t, err, "couldn't load storage due to: ", err)

	defer func() {
		if err = st.Close(); err != nil {
			log.Printf("failed to close storage: %v", err)
		}
	}()

	svc := NewShortURLService(st)
	for i, url := range urls {
		urls[i].shortUrl, err = svc.StoreUrl(url.fullUrl, ctx)
		require.NoError(t, err, "couldn't store short url")
	}

	shortUrl0, _ := svc.StoreUrl(urls[0].fullUrl, ctx)

	require.Equal(t, len(urls), svc.st.GetDbLength(), "Duplicate insertion")
	require.Equal(t, shortUrl0, urls[0].shortUrl, "Urls should match")

	shortUrl1, _ := svc.StoreUrl(urls[1].fullUrl, ctx)

	require.Equal(t, len(urls), svc.st.GetDbLength(), "Duplicate insertion")
	require.Equal(t, shortUrl1, urls[1].shortUrl, "Urls should match")
}
