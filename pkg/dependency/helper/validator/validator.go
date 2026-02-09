package validator

import (
	_validator "github.com/go-playground/validator/v10"
)

var Validate *_validator.Validate

func (r *DefaultValidator) InitValidator() *_validator.Validate {
	Validate = _validator.New(_validator.WithRequiredStructEnabled())

	return Validate
}