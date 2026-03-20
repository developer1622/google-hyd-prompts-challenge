// main.go is the entry point for the Emergency Intent Engine backend.
// It wires all services together and starts the HTTP server.
//
// Local Run:
//
//	cd eie && go run ./cmd/server/main.go
//
// Environment variables (see .env.example):
//
//	GCP_PROJECT_ID, GCP_LOCATION, GOOGLE_APPLICATION_CREDENTIALS, DATABASE_URL, PORT
package main

import (
	"context"
	"errors"
	"fmt"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"time"

	"github.com/developer1622/google-hyd-prompts-challenge/internal/db"
	"github.com/developer1622/google-hyd-prompts-challenge/internal/gemini"
	"github.com/developer1622/google-hyd-prompts-challenge/internal/handler"
	"github.com/developer1622/google-hyd-prompts-challenge/internal/ws"
	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if present (dev convenience — Cloud Run uses real env vars)
	if err := godotenv.Load(".env"); err != nil {
		log.Println("[Main] No .env file found — relying on environment variables")
	}

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	// -----------------------------------------------------------------------
	// 1. Initialise Vertex AI / Gemini client
	// -----------------------------------------------------------------------
	ctx := context.Background()
	gemClient, err := gemini.New(ctx)
	if err != nil {
		log.Fatalf("[Main] FATAL: Cannot init Gemini client: %v", err)
	}
	log.Println("[Main] Gemini 1.5 Pro client ready ✓")

	// -----------------------------------------------------------------------
	// 2. Connect to PostgreSQL (non-fatal in dev — app works without DB)
	// -----------------------------------------------------------------------
	if dbErr := db.Connect(ctx); dbErr != nil {
		log.Printf("[Main] WARNING: DB connect failed (%v) — continuing without DB", dbErr)
	} else {
		if migrErr := db.Migrate(ctx); migrErr != nil {
			log.Printf("[Main] WARNING: Schema migration failed: %v", migrErr)
		}
		if seedErr := db.SeedHospitals(ctx); seedErr != nil {
			log.Printf("[Main] WARNING: Hospital seed failed: %v", seedErr)
		}
		defer db.Close()
	}

	// -----------------------------------------------------------------------
	// 3. Set up WebSocket hub
	// -----------------------------------------------------------------------
	hub := ws.NewHub()
	log.Println("[Main] WebSocket hub ready ✓")

	// -----------------------------------------------------------------------
	// 4. Register HTTP routes
	// -----------------------------------------------------------------------
	mux := http.NewServeMux()
	api := handler.New(gemClient, hub)
	api.RegisterRoutes(mux)

	// -----------------------------------------------------------------------
	// 5. Start HTTP server with graceful shutdown
	// -----------------------------------------------------------------------
	srv := &http.Server{
		Addr:         fmt.Sprintf(":%s", port),
		Handler:      loggingMiddleware(mux),
		ReadTimeout:  60 * time.Second,
		WriteTimeout: 120 * time.Second, // Generous timeout for AI calls
		IdleTimeout:  120 * time.Second,
	}

	// Listen for OS signals for graceful shutdown (Cloud Run SIGTERM)
	quit := make(chan os.Signal, 1)
	signal.Notify(quit, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		log.Printf("[Main] 🚑 Emergency Intent Engine listening on http://localhost:%s", port)
		log.Printf("[Main] API base: http://localhost:%s/api/triage", port)
		log.Printf("[Main] Health:   http://localhost:%s/api/health", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("[Main] Server error: %v", err)
		}
	}()

	<-quit
	log.Println("[Main] Shutdown signal received — draining connections...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 15*time.Second)
	defer cancel()
	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("[Main] Shutdown error: %v", err)
	}
	log.Println("[Main] Server stopped cleanly ✓")
}

// loggingMiddleware is a simple request logger.
func loggingMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		next.ServeHTTP(w, r)
		log.Printf("[HTTP] %s %s %s", r.Method, r.URL.Path, time.Since(start))
	})
}
