package controller

import (
	"context"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
	"github.com/redis/go-redis/v9"

	"github.com/ww1489/ClanChan/internal/utils"
)

type HealthController struct {
	mysql *sqlx.DB
	redis *redis.Client
}

func NewHealthController(mysql *sqlx.DB, redis *redis.Client) *HealthController {
	return &HealthController{mysql: mysql, redis: redis}
}

func (h *HealthController) Check(c *gin.Context) {
	utils.OK(c, gin.H{"status": "ok"})
}

func (h *HealthController) Ready(c *gin.Context) {
	ctx, cancel := context.WithTimeout(c.Request.Context(), 2*time.Second)
	defer cancel()

	status := gin.H{
		"mysql": "ok",
		"redis": "ok",
	}

	if err := h.mysql.PingContext(ctx); err != nil {
		status["mysql"] = err.Error()
	}
	if err := h.redis.Ping(ctx).Err(); err != nil {
		status["redis"] = err.Error()
	}

	if status["mysql"] != "ok" || status["redis"] != "ok" {
		utils.JSON(c, http.StatusServiceUnavailable, 10006, "service unavailable", status)
		return
	}
	utils.OK(c, status)
}
