package validator

import (
	"github.com/gin-gonic/gin"
	_validator "github.com/go-playground/validator/v10"
)

type SchemaValidator interface {
	SchemaValidator(c *gin.Context, bindSchemas map[string]interface{}) error
}

type Validator interface {
	InitValidator() *_validator.Validate
}

type DefaultSchemaValidator struct{}
type DefaultValidator struct{}

func NewSchemaValidatorService() SchemaValidator {
	return &DefaultSchemaValidator{}
}

func NewValidatorService() *DefaultValidator {
	return &DefaultValidator{}
}
