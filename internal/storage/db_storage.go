package storage

import (
	"context"
	"database/sql"
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

// SQL_DUPLICATE_CODE is code of an error which represents attempt of duplicate insertion
const SQL_DUPLICATE_CODE string = "23505"

type ShortUrlStorageDb struct {
	db *sql.DB
}

func (sd *ShortUrlStorageDb) FindRow(ctx context.Context, key string) (string, error) {
	var fullUrl string
	q := `select full_url from short_urls where short_url = $1`

	err := sd.db.QueryRowContext(ctx, q, key).Scan(&fullUrl)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return "", fmt.Errorf(`key "%s" not found`, key)
		}

		return "", err
	}

	return fullUrl, nil
}

func (sd *ShortUrlStorageDb) InsertRow(ctx context.Context, shortUrl, fullUrl string) (string, error) {
	q := `insert into short_urls (short_url, full_url) 
			values ($1, $2)
			ON CONFLICT (full_url) DO UPDATE 
				SET full_url = short_urls.full_url
			RETURNING short_url`

	var dbUrl string
	err := sd.db.QueryRowContext(ctx, q, shortUrl, fullUrl).Scan(&dbUrl)
	if err != nil {
		return "", err
	}
	return dbUrl, nil
}

func (sd *ShortUrlStorageDb) StoreShortUrl(ctx context.Context, url string) (string, error) {
	for i := 0; ; i++ {
		hashString := createShortUrl(url, i)

		shortUrl, err := sd.InsertRow(ctx, hashString, url)

		if err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == SQL_DUPLICATE_CODE {
				continue
			}

			return "", err
		}

		return shortUrl, nil
	}
}

func (sd *ShortUrlStorageDb) GetFullUrl(ctx context.Context, url string) (string, error) {
	return sd.FindRow(ctx, url)
}

// Needed for unit tests interface
func (sd *ShortUrlStorageDb) GetDbLength() int {
	return 0
}

func (sd *ShortUrlStorageDb) Close() error {
	err := sd.Close()
	return err
}
