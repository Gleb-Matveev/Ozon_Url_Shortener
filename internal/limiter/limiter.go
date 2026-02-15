package limiter

import "net/http"

type Semaphore struct {
	ch chan struct{}
}

func NewSemaphore(maxRoutines int) *Semaphore {
	return &Semaphore{make(chan struct{}, maxRoutines)}
}

func (s *Semaphore) Limit(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		select {
		case s.ch <- struct{}{}:
			defer func() { <-s.ch }()
			next.ServeHTTP(w, r)
		default:
			http.Error(w, "too may requests", http.StatusTooManyRequests)
		}
	})
}
