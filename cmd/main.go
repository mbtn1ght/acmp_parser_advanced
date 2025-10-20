// main.go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"mono/app"
	"mono/dto"
	"net"
	"net/http"
	"os"
	"strings"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/html/charset"
)

// конфиг сервера
type Config struct {
	Port string
}

func main() {
	// init logger
	log.Logger = log.Output(zerolog.ConsoleWriter{Out: os.Stdout})
	log.Info().Msg("logger initialized")

	// config
	cfg := Config{
		Port: "8080",
	}

	// context
	ctx := context.Background()

	if err := app.Run(ctx, cfg); err != nil {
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
func handlerGetData(w http.ResponseWriter, r *http.Request) {
	log.Info().Msg("GET /v1/get_data called")

	row, err := fetchFirstRow()
	if err != nil {
		log.Error().Err(err).Msg("failed to fetch data")
		w.WriteHeader(http.StatusInternalServerError)
		json.NewEncoder(w).Encode(map[string]string{"error": err.Error()})
		return
	}

	log.Info().Msg("successfully fetched first row")
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(row)
}

// --- fetchFirstRow: получает первую строку таблицы ---
func fetchFirstRow() (dto.GetData, error) {
	URL := "https://acmp.ru/index.asp?main=status"
	r, err := http.Get(URL)
	if err != nil {
		return dto.GetData{}, err
	}
	defer r.Body.Close()

	if r.StatusCode != 200 {
		return dto.GetData{}, errors.New("failed to load page: " + r.Status)
	}

	utf8Reader, err := charset.NewReader(r.Body, r.Header.Get("Content-Type"))
	if err != nil {
		return dto.GetData{}, err
	}

	doc, err := goquery.NewDocumentFromReader(utf8Reader)
	if err != nil {
		return dto.GetData{}, err
	}

	var row dto.GetData
	found := false

	doc.Find("table tr").EachWithBreak(func(i int, s *goquery.Selection) bool {
		cells := s.Find("td")
		if cells.Length() == 9 { // ожидаем 9 колонок
			row = dto.GetData{
				ID:       clean(cells.Eq(0).Text()),
				Date:     clean(cells.Eq(1).Text()),
				Author:   clean(cells.Eq(2).Text()),
				Task:     clean(cells.Eq(3).Text()),
				Language: clean(cells.Eq(4).Text()),
				Result:   clean(cells.Eq(5).Text()),
				Test:     clean(cells.Eq(6).Text()),
				Time:     clean(cells.Eq(7).Text()),
				Memory:   clean(cells.Eq(8).Text()),
			}
			found = true
			return false // break
		}
		return true // continue
	})

	if !found {
		return dto.GetData{}, errors.New("no valid table row found")
	}

	return row, nil
}

// --- clean строки ---
func clean(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	s = strings.TrimSpace(s)
	return s
}

// --- HTTP сервер ---
type Server struct {
	server *http.Server
}

func NewServer(handler http.Handler, cfg Config) *Server {
	httpServer := &http.Server{
		Handler:      handler,
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 20 * time.Second,
		Addr:         net.JoinHostPort("", cfg.Port),
	}

	s := &Server{server: httpServer}

	go s.start()

	log.Info().Msgf("http server: started on port %s", cfg.Port)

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
