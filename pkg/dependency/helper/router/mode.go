package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/env"
)

var router *gin.Engine

func (r *DefaultRouter) InitGin(env *env.ConfigEnvironment) *gin.Engine {
	gin.SetMode(env.GIN_MODE)

	router = gin.New()

	return router
}
