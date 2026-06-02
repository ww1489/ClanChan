package v1

import (
	"net/http"

	"github.com/gin-gonic/gin"

	appconfig "github.com/ww1489/ClanChan/internal/config"
	"github.com/ww1489/ClanChan/internal/controller"
)

func SetupRoutes(router *gin.Engine, runtimeConfig appconfig.RuntimeConfig) {
	healthController := controller.NewHealthController(runtimeConfig.MySQL, runtimeConfig.Redis)

	router.GET("/health", healthController.Check)

	api := router.Group("/api/v1")
	{
		api.GET("/health", healthController.Check)
		api.GET("/ready", healthController.Ready)

		api.GET("", func(c *gin.Context) {
			c.JSON(http.StatusOK, gin.H{
				"code":    0,
				"message": "ok",
				"data": gin.H{
					"name":    "clanchan",
					"version": "v1",
				},
			})
		})
	}
}
