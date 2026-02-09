package helper

import (
	"github.com/gin-gonic/gin"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/env"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/http"
	"github.com/gui-sc/api-crud/pkg/dependency/helper/validator"
	"github.com/sirupsen/logrus"
)

type Helpers struct {
	Logger         *logrus.Logger
	Env            *env.ConfigEnvironment
	Router         *gin.Engine
	HttpResponse   http.Response
	HttpError      http.Error
	RequestHandler http.Handler
	ParseSchema    validator.SchemaValidator
}
