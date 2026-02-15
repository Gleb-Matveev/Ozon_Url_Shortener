package main

import (
	"log"
	"net/http"
	"runtime"
	"time"
	"url_shortener/internal"
	"url_shortener/internal/controller"
	"url_shortener/internal/limiter"
	"url_shortener/internal/service"
	"url_shortener/internal/storage"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func main() {
	configService := internal.NewConfigService()

	st, err := storage.NewStorage(configService.GetStorageType(), configService.GetDbConnectionUrl())

	if err != nil {
		log.Fatal(err)
	}

	defer func() {
		if err = st.Close(); err != nil {
			log.Printf("failed to close storage: %v", err)
		}
	}()

	svc := service.NewShortURLService(st)
	ctrl := controller.NewShortUrlController(svc)
	sem := limiter.NewSemaphore(runtime.NumCPU())

	mux := http.NewServeMux()
	mux.Handle("GET /", sem.Limit(ctrl.GetShortUrl()))
	mux.Handle("POST /", sem.Limit(ctrl.StoreShortUrlRouter()))

	srv := &http.Server{
		Addr:              configService.GetAppPort(),
		Handler:           mux,
		ReadHeaderTimeout: 5 * time.Second,
		ReadTimeout:       10 * time.Second,
		WriteTimeout:      10 * time.Second,
		IdleTimeout:       60 * time.Second,
	}

	log.Fatal(srv.ListenAndServe())
}
