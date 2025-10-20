package httpserver

import (
	"errors"
	"context"
	"github.com/rs/zerolog/log"
	"mono/config"
	"net"
	"net/http"
	"time"
)

// --- HTTP сервер ---
type Server struct {
	server *http.Server
}

func New(handler http.Handler, c config.Config) *Server {
	httpServer := &http.Server{
		Handler:      handler,
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 20 * time.Second,
		Addr:         net.JoinHostPort("", c.Port),
	}

	s := &Server{server: httpServer}

	go s.start()

	log.Info().Msgf("http server: started on port %s", c.Port)

	return s
}

func (s *Server) start() {
	err := s.server.ListenAndServe()
	if err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error().Err(err).Msg("http server: ListenAndServe")
	}
}

func (s *Server) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()

	err := s.server.Shutdown(ctx)
	if err != nil {
		log.Error().Err(err).Msg("http server: Shutdown")
	}

	log.Info().Msg("http server: closed")
}
