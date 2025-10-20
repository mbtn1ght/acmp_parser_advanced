// main.go
package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net"
	"net/http"
	"os"
	"os/signal"
	"reflect"
	"strings"
	"syscall"
	"time"

	"github.com/PuerkitoBio/goquery"
	"github.com/go-chi/chi/v5"
	"github.com/joho/godotenv"
	"github.com/kelseyhightower/envconfig"
	"github.com/rs/zerolog"
	"github.com/rs/zerolog/log"
	"golang.org/x/net/html/charset"
)

////////////////////////////////////////////////////////////////////////////////
// main
////////////////////////////////////////////////////////////////////////////////

// пакет: main
// main() максимально компактный: конфиг -> логгер -> app.Run
func main() {
	c, err := configNew()
	if err != nil {
		log.Fatal().Err(err).Msg("config.New")
	}

	loggerInit(c.Logger)

	ctx := context.Background()

	if err := appRun(ctx, c); err != nil {
		log.Error().Err(err).Msg("app.Run")
		os.Exit(1)
	}
}

////////////////////////////////////////////////////////////////////////////////
// пакет: config
////////////////////////////////////////////////////////////////////////////////

// Config хранит конфигурацию приложения
type Config struct {
	HTTP   HTTPConfig
	Logger LoggerConfig
	// при необходимости можно добавить DB/Redis и т.д.
}

type HTTPConfig struct {
	Port string `default:"8080" envconfig:"HTTP_PORT"`
}

type LoggerConfig struct {
	Level      string `default:"info" envconfig:"LOG_LEVEL"`
	TimeFormat string `default:"2006-01-02T15:04:05Z07:00" envconfig:"LOG_TIME_FORMAT"`
}

// пакет: config
// configNew загружает .env (если есть) и парсит переменные окружения в Config
func configNew() (Config, error) {
	// загружаем .env, если его нет — продолжаем
	_ = godotenv.Load()

	var cfg Config
	// Префикс пустой, так как используем явные envconfig tags
	if err := envconfig.Process("", &cfg); err != nil {
		return Config{}, err
	}

	// дефолты (envconfig уже установил теги default, но на всякий случай)
	if cfg.HTTP.Port == "" {
		cfg.HTTP.Port = "8080"
	}
	if cfg.Logger.TimeFormat == "" {
		cfg.Logger.TimeFormat = time.RFC3339
	}
	if cfg.Logger.Level == "" {
		cfg.Logger.Level = "info"
	}
	return cfg, nil
}

////////////////////////////////////////////////////////////////////////////////
// пакет: logger
////////////////////////////////////////////////////////////////////////////////

// пакет: logger
// loggerInit настраивает глобальный zerolog логгер
func loggerInit(cfg LoggerConfig) {
	level, err := zerolog.ParseLevel(cfg.Level)
	if err != nil {
		level = zerolog.InfoLevel
	}
	zerolog.SetGlobalLevel(level)

	// Читабельный консольный вывод (удобно для локальной разработки)
	consoleWriter := zerolog.ConsoleWriter{
		Out:        os.Stdout,
		TimeFormat: cfg.TimeFormat,
	}

	logger := zerolog.New(consoleWriter).With().Timestamp().Logger()
	log.Logger = logger
	log.Info().Msg("logger initialized")
}

////////////////////////////////////////////////////////////////////////////////
// пакет: app
////////////////////////////////////////////////////////////////////////////////

// пакет: app
// appRun собирает зависимости, запускает сервер и ждёт сигнала на останов
func appRun(ctx context.Context, cfg Config) error {
	// --- adapters (заглушки) ---
	redisClient := adaptersNewRedis()
	pgPool := adaptersNewPG()

	// --- usecase (бизнес-логика) ---
	const sourceURL = "https://acmp.ru/index.asp?main=status"
	uc := usecaseNewFetcher(sourceURL)

	// --- router & controller ---
	r := routerNew()
	// регистрируем контроллер v1, ручка: GET /v1/get_data
	controllerV1Register(r, uc)

	// --- httpserver ---
	httpSrv := httpserverNew(r, httpserverConfig{
		Port:         cfg.HTTP.Port,
		ReadTimeout:  20 * time.Second,
		WriteTimeout: 20 * time.Second,
	})

	log.Info().Msgf("App started on port %s", cfg.HTTP.Port)

	// --- graceful shutdown ---
	sig := make(chan os.Signal, 1)
	signal.Notify(sig, syscall.SIGINT, syscall.SIGTERM)

	<-sig // ждём сигнала

	log.Info().Msg("App got signal to stop")

	// Закрываем контроллеры/серверы/адаптеры
	httpSrv.Close()
	redisClient.Close()
	pgPool.Close()

	log.Info().Msg("App stopped")
	return nil
}

////////////////////////////////////////////////////////////////////////////////
// пакет: adapters
////////////////////////////////////////////////////////////////////////////////

// пакет: adapters
// simple redis client stub
type redisClient struct{}

func adaptersNewRedis() *redisClient {
	log.Info().Msg("redis client: init (stub)")
	return &redisClient{}
}
func (r *redisClient) Close() {
	log.Info().Msg("redis client: closed (stub)")
}

// пакет: adapters
// simple pg pool stub
type pgPool struct{}

func adaptersNewPG() *pgPool {
	log.Info().Msg("pg pool: init (stub)")
	return &pgPool{}
}
func (p *pgPool) Close() {
	log.Info().Msg("pg pool: closed (stub)")
}

////////////////////////////////////////////////////////////////////////////////
// пакет: usecase
////////////////////////////////////////////////////////////////////////////////

// пакет: dto
// DTO, который возвращаем клиенту как JSON
type GetDataOutput struct {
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

// пакет: usecase
// usecase: fetcher — парсит страницу и возвращает DTO
type fetcherUseCase struct {
	url    string
	client *http.Client
}

func usecaseNewFetcher(url string) *fetcherUseCase {
	return &fetcherUseCase{
		url:    url,
		client: &http.Client{Timeout: 15 * time.Second},
	}
}

// пакет: usecase
// GetLast - выполняет HTTP-запрос к source и извлекает последнюю строку таблицы.
// Возвращает GetDataOutput (dto)
func (u *fetcherUseCase) GetLast() (GetDataOutput, error) {
	resp, err := u.client.Get(u.url)
	if err != nil {
		return GetDataOutput{}, fmt.Errorf("request error: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		return GetDataOutput{}, fmt.Errorf("bad status code: %d", resp.StatusCode)
	}

	// Конвертация из Windows-1251 в UTF-8
	utf8r, err := charset.NewReader(resp.Body, resp.Header.Get("Content-Type"))
	if err != nil {
		return GetDataOutput{}, fmt.Errorf("charset.NewReader: %w", err)
	}

	doc, err := goquery.NewDocumentFromReader(utf8r)
	if err != nil {
		return GetDataOutput{}, fmt.Errorf("goquery parse: %w", err)
	}

	var out GetDataOutput
	found := false

	// Ищем строку таблицы, где количество td == количество полей dto (9)
	doc.Find("table tr").EachWithBreak(func(i int, s *goquery.Selection) bool {
		cells := s.Find("td")
		if cells.Length() == reflect.TypeOf(out).NumField() {
			out = GetDataOutput{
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
		return GetDataOutput{}, errors.New("no matching table row found")
	}
	return out, nil
}

func clean(s string) string {
	s = strings.ReplaceAll(s, "\u00a0", " ")
	return strings.TrimSpace(s)
}

////////////////////////////////////////////////////////////////////////////////
// пакет: router
////////////////////////////////////////////////////////////////////////////////

// пакет: router
// routerNew создаёт chi роутер и регистрирует базовые middleware (если нужно)
func routerNew() *chi.Mux {
	r := chi.NewRouter()
	// тут можно добавить middleware: logging, recoverer и т.д.
	return r
}

////////////////////////////////////////////////////////////////////////////////
// пакет: controller/v1
////////////////////////////////////////////////////////////////////////////////

// пакет: controller/v1
// controllerV1Register регистрирует v1 ручки в роутере. Ручка: GET /v1/get_data
func controllerV1Register(r *chi.Mux, uc *fetcherUseCase) {
	r.Route("/v1", func(r chi.Router) {
		r.Get("/get_data", handlerGetData(uc))
	})
}

// пакет: controller/v1
// handlerGetData — HTTP handler, вызывает usecase и отдаёт DTO как JSON
func handlerGetData(uc *fetcherUseCase) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// Контекст из запроса можно передать в usecase при необходимости
		data, err := uc.GetLast()
		if err != nil {
			log.Error().Err(err).Msg("usecase.GetLast")
			http.Error(w, "internal server error", http.StatusInternalServerError)
			return
		}
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		enc := json.NewEncoder(w)
		enc.SetIndent("", "  ")
		if err := enc.Encode(data); err != nil {
			log.Error().Err(err).Msg("json.Encode")
		}
	}
}

////////////////////////////////////////////////////////////////////////////////
// пакет: httpserver
////////////////////////////////////////////////////////////////////////////////

type httpserverConfig struct {
	Port         string
	ReadTimeout  time.Duration
	WriteTimeout time.Duration
}

// пакет: httpserver
// httpserverNew создаёт и запускает http.Server в фоне, возвращая инстанс с Close()
func httpserverNew(handler http.Handler, cfg httpserverConfig) *httpServer {
	srv := &http.Server{
		Handler:      handler,
		ReadTimeout:  cfg.ReadTimeout,
		WriteTimeout: cfg.WriteTimeout,
		Addr:         net.JoinHostPort("", cfg.Port),
	}

	h := &httpServer{srv: srv}
	go h.start()
	log.Info().Msgf("http server started on :%s", cfg.Port)
	return h
}

type httpServer struct {
	srv *http.Server
}

func (h *httpServer) start() {
	if err := h.srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
		log.Error().Err(err).Msg("http server ListenAndServe")
	}
}

// пакет: httpserver
// Close — корректно завершает работу сервера с таймаутом
func (h *httpServer) Close() {
	ctx, cancel := context.WithTimeout(context.Background(), 25*time.Second)
	defer cancel()
	if err := h.srv.Shutdown(ctx); err != nil {
		log.Error().Err(err).Msg("http server Shutdown")
	}
	log.Info().Msg("http server closed")
}
