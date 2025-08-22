package services

import (
	"reflect"
	"strings"
	"task-management/apperrors"

	"github.com/go-playground/validator/v10"
)

func init() {
	validate := validator.New()
	validate.RegisterTagNameFunc(func(fld reflect.StructField) string {
		name := strings.SplitN(fld.Tag.Get("json"), ",", 2)[0]
		if name == "-" {
			return ""
		}
		return name
	})
	Validator = validate
}

var Validator *validator.Validate

var ValidationErrors = map[string]apperrors.ServerError{
	"required": apperrors.RequiredField,
}
