// main.go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"net"
	"net/http"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-chi/chi/v5"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/html/charset"
)

// DTO для строки таблицы ACMP
type AcmpStatusRow struct {
	ID       string `json:"id"`
	Date     string `json:"date"`
	Author   string `json:"author"`
	Task     string `json:"task"`
	Language string `json:"language"`
	Result   string `json:"result"`
	Test     string `json:"test"`
	Time     string `json:"time"`
	Memory   string `json:"memory"`
}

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

	if err := Run(ctx, cfg); err != nil {
		log.Fatal().Err(err).Msg("app.Run")
	}
}

// --- app.Run ---
func Run(ctx context.Context, cfg Config) error {
	r := chi.NewRouter()

	// middleware для логирования всех запросов
	r.Use(loggingMiddleware)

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
func fetchFirstRow() (AcmpStatusRow, error) {
	URL := "https://acmp.ru/index.asp?main=status"
	r, err := http.Get(URL)
	if err != nil {
		return AcmpStatusRow{}, err
	}
	defer r.Body.Close()

	if r.StatusCode != 200 {
		return AcmpStatusRow{}, errors.New("failed to load page: " + r.Status)
	}

	utf8Reader, err := charset.NewReader(r.Body, r.Header.Get("Content-Type"))
	if err != nil {
		return AcmpStatusRow{}, err
	}

	doc, err := goquery.NewDocumentFromReader(utf8Reader)
	if err != nil {
		return AcmpStatusRow{}, err
	}

	var row AcmpStatusRow
	found := false

	doc.Find("table tr").EachWithBreak(func(i int, s *goquery.Selection) bool {
		cells := s.Find("td")
		if cells.Length() == 9 { // ожидаем 9 колонок
			row = AcmpStatusRow{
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
		return AcmpStatusRow{}, errors.New("no valid table row found")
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
