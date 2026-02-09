package env

import (
	"os"

	"github.com/go-playground/validator/v10"
	"github.com/sirupsen/logrus"
	"github.com/spf13/viper"
)

type ConfigEnvironment struct {
	GIN_MODE         string `validate:"omitempty,oneof=debug release test" default:"release"`
	PORT             string `validate:"omitempty,number" default:"8000"`
	DB_USER          string `validate:"required"`
	DB_HOST          string `validate:"required"`
	DB_PORT          string `validate:"required"`
	DB_PASSWORD      string `validate:"required"`
	DB_POOL_MAX_OPEN string `validate:"required,number"`
	DB_DATABASE      string `validate:"required"`

	GO_ENV string `validate:"required,oneof=development production"`
}

var configEnv *ConfigEnvironment

func (r *DefaultEnvironment) InitEnv(path string, logger *logrus.Logger, validate *validator.Validate) (*ConfigEnvironment, error) {
	useOS := false

	viper.SetConfigFile(path)

	if err := viper.ReadInConfig(); err != nil {
		useOS = true
	}

	configEnv = &ConfigEnvironment{
		GIN_MODE:         getEnvVar("GIN_MODE", useOS),
		PORT:             getEnvVar("PORT", useOS),
		GO_ENV:           getEnvVar("GO_ENV", useOS),
		DB_USER:          getEnvVar("DB_USER", useOS),
		DB_HOST:          getEnvVar("DB_HOST", useOS),
		DB_PORT:          getEnvVar("DB_PORT", useOS),
		DB_PASSWORD:      getEnvVar("DB_PASSWORD", useOS),
		DB_POOL_MAX_OPEN: getEnvVar("DB_POOL_MAX_OPEN", useOS),
		DB_DATABASE:      getEnvVar("DB_DATABASE", useOS),
	}

	if err := validate.Struct(configEnv); err != nil {
		logger.Errorf(`Error validating environment variables: %v`, err.Error())
		return nil, err
	}

	return configEnv, nil
}

func getEnvVar(key string, useOs bool) string {
	if useOs {
		return os.Getenv(key)
	}

	return viper.GetString(key)
}
