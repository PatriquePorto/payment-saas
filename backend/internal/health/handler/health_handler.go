package handler

import (
	"context"
	"net/http"
	"time"

	"github.com/PatriquePorto/payment-saas/backend/internal/shared/response"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/redis/go-redis/v9"
)

//HealthHandler struct to handle health check requests

type HealthHandler struct {
	db    *pgxpool.Pool
	redis *redis.Client
}

//NewHealthHandler function to create a new HealthHandler

func NewHealthHandler(db *pgxpool.Pool, redis *redis.Client) *HealthHandler {
	return &HealthHandler{
		db:    db,
		redis: redis,
	}
}

//Check method to handle health check requests

func (h *HealthHandler) Check(w http.ResponseWriter, r *http.Request) {
	ctx, cancel := context.WithTimeout(r.Context(), 2*time.Second)
	defer cancel()

	dbStatus := "ok"
	redisStatus := "ok"
	statusCode := http.StatusOK

	if err := h.db.Ping(ctx); err != nil {
		dbStatus = "error"
		statusCode = http.StatusServiceUnavailable
	}

	if err := h.redis.Ping(ctx).Err(); err != nil {
		redisStatus = "error"
		statusCode = http.StatusServiceUnavailable
	}

	response.Success(w, statusCode, "Heath check completed", map[string]string{
		"service":  "payment-saas-api",
		"postgres": dbStatus,
		"redis":    redisStatus,
	})

}
