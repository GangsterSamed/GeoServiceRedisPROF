package main

import (
	"context"
	"crypto/subtle"
	"github.com/go-chi/chi"
	"github.com/go-chi/chi/middleware"
	httpSwagger "github.com/swaggo/http-swagger"
	"log"
	"net/http"
	"net/http/pprof"
	"os"
	"os/signal"
	_ "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoServiceRedisPROF/docs"
	controller2 "studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoServiceRedisPROF/internal/controller"
	"studentgit.kata.academy/romanmalcev89665_gmail.com/go-kata/new-repository/GeoServiceRedisPROF/internal/service"
	"syscall"
	"time"
)

// @title Geo API
// @version 1.0
// @description API для поиска адресов и геокодирования.
// @host localhost:8080
// @BasePath /
func main() {
	r := chi.NewRouter()
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)

	// Реверс-прокси для других ресурсов
	proxyRev := NewReverseProxy("hugo", "1313")
	r.Group(func(r chi.Router) {
		r.Use(proxyRev.ReverseProxy)
	})

	responder := controller2.JSONResponder{}
	geoService := service.NewGeoService("f919341d58ff42a1dd921a08dfbe3cff37ab28c8", "3c2cbee34058c7435e49fdfd1d8f183532aa139c") // исправлено использование NewGeoService

	// Создаём Redis-кэш
	cache, err := service.NewRedisCache("redis:6379", "", 0, 5*time.Minute)
	if err != nil {
		log.Fatalf("Ошибка подключения к Redis: %v", err)
	}

	// Создаём прокси
	proxyGeo := service.NewGeoServiceProxy(geoService, cache)

	addressController := controller2.NewAddressController(responder, proxyGeo)

	r.Get("/api", apiHandler)

	r.Route("/api/address", func(r chi.Router) {
		r.Post("/search", addressController.AddressSearchHandler)
		r.Post("/geocode", addressController.AddressGeocodeHandler)
	})

	// Настройка Swagger UI
	r.Get("/swagger/*", httpSwagger.WrapHandler)

	// Защищённый маршрут для pprof
	r.Route("/mycustompath/pprof", func(r chi.Router) {
		// Добавляем Basic Auth для защиты профайлера
		r.Use(basicAuthMiddleware)

		// Указываем стандартные pprof эндпоинты
		r.Get("/allocs", http.HandlerFunc(pprof.Handler("allocs").ServeHTTP))
		r.Get("/block", http.HandlerFunc(pprof.Handler("block").ServeHTTP))
		r.Get("/cmdline", http.HandlerFunc(pprof.Cmdline).ServeHTTP)
		r.Get("/goroutine", http.HandlerFunc(pprof.Handler("goroutine").ServeHTTP))
		r.Get("/heap", http.HandlerFunc(pprof.Handler("heap").ServeHTTP))
		r.Get("/mutex", http.HandlerFunc(pprof.Handler("mutex").ServeHTTP))
		r.Get("/profile", http.HandlerFunc(pprof.Profile).ServeHTTP)
		r.Get("/threadcreate", http.HandlerFunc(pprof.Handler("threadcreate").ServeHTTP))
		r.Get("/trace", http.HandlerFunc(pprof.Trace).ServeHTTP)
		r.Get("/debug/pprof/goroutine", http.HandlerFunc(pprof.Handler("goroutine").ServeHTTP))
	})

	// Создание HTTP-сервера
	server := &http.Server{
		Addr:         ":8080",
		Handler:      r,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	// Создание канала для получения сигналов остановки
	stop := make(chan os.Signal, 1)
	signal.Notify(stop, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		// Запуск сервера
		log.Println("Server running on :8080")
		if err := http.ListenAndServe(":8080", r); err != nil {
			log.Fatal(err)
		}
	}()

	// Ожидание сигнала остановки
	<-stop
	log.Println("Received shutdown signal, shutting down...")
	// Создание контекста с таймаутом для graceful shutdown
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	// Остановка сервера с использованием graceful shutdown
	if err := server.Shutdown(ctx); err != nil {
		log.Fatalf("Error during shutdown: %v", err)
	}

	log.Println("Server stopped gracefully")
}

// Маршрут для теста API
//
// @Summary Test endpoint
// @Description Returns a simple message
// @Accept  json
// @Produce  json
// @Success 200 {string} string "OK"
// @Router /api [get]
func apiHandler(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("Hello from API"))
}

// basicAuthMiddleware проверяет логин и пароль для доступа к профайлерам
// basicAuthMiddleware проверяет логин и пароль для доступа к профайлерам
func basicAuthMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		// Проверка логина и пароля
		username, password, ok := r.BasicAuth()
		if !ok || subtle.ConstantTimeCompare([]byte(username), []byte("admin")) != 1 ||
			subtle.ConstantTimeCompare([]byte(password), []byte("password")) != 1 {
			w.Header().Set("WWW-Authenticate", `Basic realm="Restricted"`)
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}
		next.ServeHTTP(w, r)
	})
}
