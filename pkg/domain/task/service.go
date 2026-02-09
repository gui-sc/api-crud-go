package task

import (
	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency"
)

type Handler interface {
	Create(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error)
	GetById(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error)
	Get(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error)
	Update(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error)
	Delete(dependencies *dependency.Dependency) func(c *gin.Context) (interface{}, error)
}

type DefaultHandler struct{}

func NewHandler() Handler {
	return &DefaultHandler{}
}
