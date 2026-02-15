package storage

import (
	"context"
	"log"
	"regexp"
	"sync"
	"testing"
)

func TestCreateShortUrl(t *testing.T) {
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

			if len(hashString) != 10 {
				t.Fatalf("expected length 10, got %d (%s)", len(hashString), hashString)
			}

			if !re.MatchString(hashString) {
				t.Fatalf("url contains invalid characters: %s", hashString)
			}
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
	if err != nil {
		t.Fatal("couldn't load storage due to: ", err)
	}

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
			if e != nil {
				t.Fatalf("failed to store url %s: %v", urls1[i].fullUrl, e)
			}

			urls1[i].shortUrl = shortUrl
		}(i)
	}

	for i := range urls2 {
		wg.Add(1)

		go func(i int) {
			defer wg.Done()

			shortUrl, e := st.StoreShortUrl(ctx, urls2[i].fullUrl)
			if e != nil {
				t.Fatalf("failed to store url %s: %v", urls2[i].fullUrl, e)
			}

			urls2[i].shortUrl = shortUrl
		}(i)
	}

	wg.Wait()

	if st.GetDbLength() != resultLen {
		t.Fatalf("db length should be %d, but it is %d", resultLen, st.GetDbLength())
	}
}
