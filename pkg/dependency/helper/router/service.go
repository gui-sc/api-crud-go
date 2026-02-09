package router

import (
	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/env"
)

type Router interface {
	InitGin(env *env.ConfigEnvironment) *gin.Engine
}

type DefaultRouter struct{}

func NewRouterService() Router {
	return &DefaultRouter{}
}
