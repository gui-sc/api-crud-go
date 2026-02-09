package api

import (
	"context"

	"github.com/gin-gonic/gin"
	v1 "github.com/gui-sc/api-crud/internal/api/v1"
	"github.com/gui-sc/api-crud/pkg/dependency"
	"github.com/gui-sc/api-crud/pkg/domain"
)

func Router(ctx context.Context, dependencies *dependency.Dependency, domains *domain.Domains) *gin.Engine {
	router := dependencies.Helper.Router

	router.GET("/healthz", func(c *gin.Context) {
		c.JSON(200, gin.H{"status": "ok"})
	})

	apiV1Router := router.Group("/v1")

	v1.Routes(ctx, dependencies, domains, apiV1Router)

	return router
}
