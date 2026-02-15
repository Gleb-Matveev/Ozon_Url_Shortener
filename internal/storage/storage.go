package storage

import (
	"context"
	"crypto/sha256"
	"database/sql"
	"encoding/base64"
	"fmt"
	"strconv"
	"strings"
	"time"
)

type TypeOfStorage int

const (
	InMemory TypeOfStorage = iota
	Postgres
)

type Storage interface {
	StoreShortUrl(ctx context.Context, url string) (string, error)
	GetFullUrl(ctx context.Context, url string) (string, error)
	GetDbLength() int
	Close() error
}

func NewStorage(typeOfStorage TypeOfStorage, connectionUrl string) (Storage, error) {
	switch typeOfStorage {
	case InMemory:
		return &ShortUrlStorageMemory{
			shortToFull: make(map[string]string),
			fullToShort: make(map[string]string),
		}, nil
	case Postgres:
		db, err := sql.Open("pgx", connectionUrl)
		if err != nil {
			return nil, fmt.Errorf("unable to connect to database: %v", err)
		}

		db.SetMaxOpenConns(30)
		db.SetMaxIdleConns(30)
		db.SetConnMaxLifetime(30 * time.Minute)
		db.SetConnMaxIdleTime(15 * time.Minute)

		return &ShortUrlStorageDb{
			db: db,
		}, nil
	default:
		return nil, fmt.Errorf("unknown storage type: %v", typeOfStorage)
	}
}

func createShortUrl(url string, i int) string {
	data := []byte(url + strconv.FormatInt(int64(i), 10))
	hashBytes := sha256.Sum256(data)
	hashString := base64.RawURLEncoding.EncodeToString(hashBytes[:])[:10]
	hashString = strings.ReplaceAll(hashString, "-", "_")

	/* if i == 0 {
		hashString = "Av9s78_sLm" // for testing collision handling
	} */

	return hashString
}
