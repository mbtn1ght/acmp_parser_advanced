package app

import (
	"context"
	"mono/config"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	v1 "mono/controller"
	"mono/httpserver"
	"mono/logger"
	"os"
	"os/signal"
	"syscall"
)

// --- app.Run --
func Run(ctx context.Context, c config.Config) error {
	r := chi.NewRouter()

	// middleware для логирования всех запросов
	r.Use(logger.loggingMiddleware)

	// регистрируем ручку /v1/get_data
	r.Get("/v1/get_data", v1.handlerGetData)

	// http server
	httpServer := httpserver.New(r, c)

	log.Info().Msgf("App started on port %s", c.Port)

	// ожидание сигнала
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Info().Msg("App got signal to stop")

	httpServer.Close()

	log.Info().Msg("App stopped")

	return nil
}
