package v1

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency"
	"github.com/gui-sc/api-crud/pkg/domain"
)

func Routes(ctx context.Context, dependencies *dependency.Dependency, domains *domain.Domains, apiV1Router *gin.RouterGroup) {
	apiV1Router.POST("/tasks", dependencies.Helper.RequestHandler.RequestHandler(dependencies.Helper.Logger, domains.Task.Create(dependencies)))
	apiV1Router.GET("/tasks/:id", dependencies.Helper.RequestHandler.RequestHandler(dependencies.Helper.Logger, domains.Task.GetById(dependencies)))
	apiV1Router.GET("/tasks", dependencies.Helper.RequestHandler.RequestHandler(dependencies.Helper.Logger, domains.Task.Get(dependencies)))
	apiV1Router.PATCH("/tasks/:id", dependencies.Helper.RequestHandler.RequestHandler(dependencies.Helper.Logger, domains.Task.Update(dependencies)))
	apiV1Router.DELETE("/tasks/:id", dependencies.Helper.RequestHandler.RequestHandler(dependencies.Helper.Logger, domains.Task.Delete(dependencies)))
}
