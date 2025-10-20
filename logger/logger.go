package logger

import (
	"github.com/rs/zerolog/log"
	"net/http"
)

// --- middleware для логирования ---
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		log.Info().
			Str("method", r.Method).
			Str("url", r.URL.String()).
			Msg("incoming request")
		next.ServeHTTP(w, r)
	})
}
