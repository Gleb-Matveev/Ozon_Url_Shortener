package controller

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"time"
	"url_shortener/internal/service"
)

type ShortUrlController struct {
	svc *service.ShortUrlService
}

type ReqBody struct {
	URL string `json:"url"`
}

func NewShortUrlController(svc *service.ShortUrlService) *ShortUrlController {
	return &ShortUrlController{svc: svc}
}

func (ctrl *ShortUrlController) GetShortUrl() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
		defer cancel()

		url := r.URL.Query().Get("url")

		fullUrl, err := ctrl.svc.GetUrl(url, ctx)

		if err != nil {
			fmt.Println(err)
			w.Write([]byte(err.Error()))
		} else {
			w.Write([]byte(fullUrl))
		}
	}
}

func (ctrl *ShortUrlController) StoreShortUrlRouter() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 120*time.Second)
		defer cancel()
		var reqBody ReqBody

		err := json.NewDecoder(r.Body).Decode(&reqBody)
		if err != nil {
			http.Error(w, "bad request", http.StatusBadRequest)
			return
		}

		shortUrl, err := ctrl.svc.StoreUrl(reqBody.URL, ctx)

		if err != nil {
			fmt.Println(err)
			w.Write([]byte(err.Error() + "\n"))
			if shortUrl != "" {
				w.Write([]byte("Short url: " + shortUrl))
			}
		} else {
			w.Write([]byte(shortUrl))
		}
	}
}
