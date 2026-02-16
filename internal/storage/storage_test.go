package storage

import (
	"context"
	"log"
	"regexp"
	"sync"
	"testing"

	"github.com/stretchr/testify/require"
)

func TestCreateShortUrl(t *testing.T) {
	expectedLen := 10
	tests := []struct {
		name string
		url  string
	}{
		{"wiki", "https://www.wikipedia.org/"},
		{"github", "https://github.com/"},
		{"godoc", "https://pkg.go.dev/database/sql#Conn.QueryRowContext"},
		{"godev", "https://go.dev/"},
		{"paypal", "https://www.paypal.com/nl/webapps/mpp/send-money-online?locale.x=nl_NL"},
	}
	re := regexp.MustCompile(`^[a-zA-Z0-9_]{10}$`)

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			hashString := createShortUrl(tt.url, 0)

			require.Equal(t, len(hashString), expectedLen, "Expected length has to be: %d", expectedLen)

			require.True(t, re.MatchString(hashString), "url contains invalid characters: %s", hashString)
		})
	}
}

func TestParallelStores(t *testing.T) {
	ctx := context.Background()
	var wg sync.WaitGroup

	resultLen := 8
	var urls1 = []struct {
		shortUrl string
		fullUrl  string
	}{
		{"", "https://www.wikipedia.org/"},
		{"", "https://github.com/"},
		{"", "https://pkg.go.dev/database/sql#Conn.QueryRowContext"},
		{"", "https://go.dev/"},
		{"", "https://www.paypal.com/nl/webapps/mpp/send-money-online?locale.x=nl_NL"},
	}

	var urls2 = []struct {
		shortUrl string
		fullUrl  string
	}{
		{"", "https://www.wikipedia.org/"},
		{"", "https://github.com/"},
		{"", "https://text-compare.com/"},
		{"", "https://www.youtube.com/"},
		{"", "https://app.overnight.fi/"},
	}

	st, err := NewStorage(InMemory, "")
	require.NoError(t, err, "couldn't load storage due to: ", err)

	defer func() {
		if err = st.Close(); err != nil {
			log.Printf("failed to close storage: %v", err)
		}
	}()

	for i := range urls1 {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			shortUrl, e := st.StoreShortUrl(ctx, urls1[i].fullUrl)
			require.NoError(t, e, "couldn't store short url")

			urls1[i].shortUrl = shortUrl
		}(i)
	}

	for i := range urls2 {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			shortUrl, e := st.StoreShortUrl(ctx, urls2[i].fullUrl)
			require.NoError(t, e, "couldn't store short url")

			urls2[i].shortUrl = shortUrl
		}(i)
	}

	wg.Wait()

	require.Equal(t, resultLen, st.GetDbLength(), "Expected length has to equal %d", resultLen)
}
