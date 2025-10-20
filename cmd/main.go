// main.go
package main

import (
	"context"
	"errors"
	"mono/app"
	"net"
	"net/http"
	"os"
	"time"
	"mono/config"

	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
)

// конфиг сервера

func main() {
	// init logger
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	log.Info().Msg("logger initialized")

	// config
	c, err := config.New()

	// context
	ctx := context.Background()
	err := app.Run(ctx, c)

	if err != nil {
		log.Fatal().Err(err).Msg("app.Run")
	}
}

// --- app.Run ---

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

// --- handler /v1/get_data ---
