package app

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	"mono/logger"
	"os"
	"os/signal"
	"syscall"
)

// --- app.Run --
func Run(ctx context.Context, cfg Config) error {
	r := chi.NewRouter()

	// middleware для логирования всех запросов
	r.Use(logger.loggingMiddleware)

	// регистрируем ручку /v1/get_data
	r.Get("/v1/get_data", handlerGetData)

	// http server
	httpServer := NewServer(r, cfg)

	log.Info().Msgf("App started on port %s", cfg.Port)

	// ожидание сигнала
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Info().Msg("App got signal to stop")

	httpServer.Close()

	log.Info().Msg("App stopped")

	return nil
}
