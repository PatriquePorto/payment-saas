package main

import (
	"context"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/cors"
	"github.com/joho/godotenv"

	"github.com/PatriquePorto/payment-saas/backend/internal/shared/cache"
	"github.com/PatriquePorto/payment-saas/backend/internal/shared/database"
)

func main() {
	_ = godotenv.Load()

	port := getEnv("APP_PORT", "8080")

	db, err := database.NewPostgresConnection(os.Getenv("DATABASE_URL"))
	if err != nil {
		log.Fatalf("postgres connection error: %v", err)
	}
	defer db.Close()

	redisClient, err := cache.NewRedisClient(
		os.Getenv("REDIS_ADDR"),
		os.Getenv("REDIS_PASSWORD"),
		os.Getenv("REDIS_DB"),
	)
	if err != nil {
		log.Fatalf("redis connection error: %v", err)
	}
	defer redisClient.Close()

	r := chi.NewRouter()

	r.Use(cors.Handler(cors.Options{
		AllowedOrigins:   []string{"http://localhost:3000"},
		AllowedMethods:   []string{"GET", "POST", "PUT", "PATCH", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token", "Idempotency-Key"},
		AllowCredentials: true,
		MaxAge:           300,
	}))

	r.Get("/health", func(w http.ResponseWriter, r *http.Request) {
		ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
		defer cancel()

		dbStatus := "ok"
		redisStatus := "ok"

		if err := db.Ping(ctx); err != nil {
			dbStatus = "error"
		}

		if err := redisClient.Ping(ctx).Err(); err != nil {
			redisStatus = "error"
		}

		w.Header().Set("Content-Type", "application/json")

		if dbStatus != "ok" || redisStatus != "ok" {
			w.WriteHeader(http.StatusServiceUnavailable)
		} else {
			w.WriteHeader(http.StatusOK)
		}

		_, _ = w.Write([]byte(fmt.Sprintf(
			`{"status":"ok","service":"payment-saas-api","postgres":"%s","redis":"%s"}`,
			dbStatus,
			redisStatus,
		)))
	})

	addr := fmt.Sprintf(":%s", port)

	log.Printf("API running on http://localhost%s", addr)

	if err := http.ListenAndServe(addr, r); err != nil {
		log.Fatal(err)
	}
}

func getEnv(key, fallback string) string {
	value := os.Getenv(key)
	if value == "" {
		return fallback
	}

	return value
}
