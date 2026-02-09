package server

import (
	"context"

	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency/helper"
)

type Server interface {
	Run(ctx context.Context, helpers *helper.Helpers, router *gin.Engine)
}

type DefaultServer struct{}

func NewServerService() Server {
	return &DefaultServer{}
}
