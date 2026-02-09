package env

import (
	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
)

type Environment interface {
	InitEnv(path string, logger *logrus.Logger, validate *validator.Validate) (*ConfigEnvironment, error)
}

type DefaultEnvironment struct{}

func NewEnvService() Environment {
	return &DefaultEnvironment{}
}
