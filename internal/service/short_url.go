package service

import (
	"context"
	"errors"
	urllib "net/url"
	"url_shortener/internal/storage"
)

type ShortUrlService struct {
	st storage.Storage
}

func NewShortURLService(st storage.Storage) *ShortUrlService {
	return &ShortUrlService{st: st}
}

func (s *ShortUrlService) StoreUrl(url string, ctx context.Context) (string, error) {
	err := validateUrl(url)
	if err != nil {
		return "", err
	}
	shortUrl, err := s.st.StoreShortUrl(ctx, url)
	return shortUrl, err
}

func (s *ShortUrlService) GetUrl(url string, ctx context.Context) (string, error) {
	fullUrl, err := s.st.GetFullUrl(ctx, url)
	return fullUrl, err
}

func validateUrl(url string) error {
	u, err := urllib.ParseRequestURI(url)

	if err != nil {
		return err
	}

	if u.Scheme != "http" && u.Scheme != "https" {
		return errors.New("invalid url")
	}

	if u.Host == "" {
		return errors.New("invalid url")
	}

	return nil
}
