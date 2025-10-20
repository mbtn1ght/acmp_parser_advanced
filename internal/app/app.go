package app

import (
	"context"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog/log"
	"mono/config"
	"mono/internal/controller"
	"mono/pkg/httpserver"
	"mono/pkg/logger"
	"os"
	"os/signal"
	"syscall"
)

func Run(ctx context.Context, c config.Config) error {

	r := chi.NewRouter()
	r.Use(logger.LoggingMiddleware)
	r.Get("/v1/get_data", v1.HandlerGetData)

	httpServer := httpserver.New(r, c)

	log.Info().Msgf("App started on port %s", c.Port)

	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)
	<-sig

	log.Info().Msg("App got signal to stop")

	httpServer.Close()

	log.Info().Msg("App stopped")

	return nil
}
