package storage

import (
	"context"
	"errors"
	"sync"
)

type ShortUrlStorageMemory struct {
	mu          sync.RWMutex
	shortToFull map[string]string
	fullToShort map[string]string
}

func (sm *ShortUrlStorageMemory) StoreShortUrl(ctx context.Context, url string) (string, error) {
	sm.mu.RLock()
	if val, inMap := sm.fullToShort[url]; inMap {
		sm.mu.RUnlock()
		return val, nil
	}
	sm.mu.RUnlock()

	sm.mu.Lock()
	defer sm.mu.Unlock()

	if val, inMap := sm.fullToShort[url]; inMap {
		return val, nil
	}

	for i := 0; ; i++ {
		hashString := createShortUrl(url, i)

		if _, inMap := sm.shortToFull[hashString]; inMap {
			continue
		}

		sm.shortToFull[hashString] = url
		sm.fullToShort[url] = hashString
		return hashString, nil
	}
}

func (sm *ShortUrlStorageMemory) GetFullUrl(ctx context.Context, url string) (string, error) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	if el, inMap := sm.shortToFull[url]; inMap {
		return el, nil
	}
	return "", errors.New("url not found")
}

func (sm *ShortUrlStorageMemory) GetDbLength() int {
	return len(sm.fullToShort)
}

func (sm *ShortUrlStorageMemory) Close() error { return nil }
