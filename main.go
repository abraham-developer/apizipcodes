package main

import (
	"context"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"

	"github.com/abrahamcalf/apizipcodes/internal/config"
	"github.com/abrahamcalf/apizipcodes/internal/handler"
	"github.com/abrahamcalf/apizipcodes/internal/store"
)


func main() {
	cfg := config.Load()

	logger := log.New(os.Stdout, "", log.LstdFlags)

	// ── Data store ──────────────────────────────────────────────────────────
	s := store.New()
	logger.Printf("cargando datos desde %s …", cfg.DataPath)
	if err := s.LoadFromFile(cfg.DataPath); err != nil {
		logger.Fatalf("error al cargar datos: %v", err)
	}
	st := s.GetStats()
	logger.Printf("datos cargados: %d registros | %d estados | %d municipios | %d ciudades",
		st.TotalRecords, st.TotalStates, st.TotalMunicipalities, st.TotalCities)

	// ── Router ───────────────────────────────────────────────────────────────
	h := handler.New(s)
	r := chi.NewRouter()

	r.Use(middleware.RequestID)
	r.Use(middleware.RealIP)
	r.Use(middleware.Logger)
	r.Use(middleware.Recoverer)
	r.Use(middleware.Compress(5))
	r.Use(corsMiddleware)

	// Documentación (Swagger UI + OpenAPI spec + assets estáticos embebidos)
	handler.RegisterDocs(r)

	// Health check (sin prefijo de versión para facilitar el monitoreo)
	r.Get("/health", h.Health)

	// API v1
	r.Route("/v1", func(r chi.Router) {
		r.Get("/stats", h.Stats)

		// Catálogos
		r.Get("/states", h.ListStates)
		r.Get("/municipalities", h.ListMunicipalities) // ?estado=X
		r.Get("/cities", h.ListCities)                 // ?estado=X

		// Búsqueda por código postal
		r.Get("/zip/{codigo}", h.GetByZip)

		// Búsqueda por estado / municipio / ciudad (con paginación)
		r.Get("/state/{estado}", h.GetByState)
		r.Get("/municipality", h.GetByMunicipality) // ?estado=X&municipio=Y
		r.Get("/city", h.GetByCity)                 // ?estado=X&ciudad=Y

		// Búsqueda libre
		r.Get("/search", h.Search)

		// Administración
		r.Post("/admin/reload", h.Reload)
	})

	// ── Server ───────────────────────────────────────────────────────────────
	srv := &http.Server{
		Addr:         cfg.Address(),
		Handler:      r,
		ReadTimeout:  15 * time.Second,
		WriteTimeout: 60 * time.Second,
		IdleTimeout:  120 * time.Second,
	}

	// Start in background
	go func() {
		logger.Printf("servidor escuchando en http://%s", cfg.Address())
		if err := srv.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			logger.Fatalf("error del servidor: %v", err)
		}
	}()

	// Graceful shutdown
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)
	<-quit

	logger.Println("apagando servidor…")
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()
	if err := srv.Shutdown(ctx); err != nil {
		logger.Fatalf("error al apagar el servidor: %v", err)
	}
	logger.Println("servidor detenido correctamente")
}

// corsMiddleware agrega cabeceras CORS permisivas (ideal para desarrollo).
// En producción restringe los orígenes según tus necesidades.
func corsMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization")

		if r.Method == http.MethodOptions {
			w.WriteHeader(http.StatusNoContent)
			return
		}
		next.ServeHTTP(w, r)
	})
}
