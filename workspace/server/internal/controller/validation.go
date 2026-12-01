package controller

import (
	"encoding/json"
	"errors"
	"fmt"
	"reflect"
	"strings"

	"github.com/gin-gonic/gin/binding"
	"github.com/go-playground/validator/v10"

	"github.com/bibimoni/travel-planner/workspace/server/internal/model"
)

// Field errors name fields by their JSON tag, the name the client sent.
func init() {
	if v, ok := binding.Validator.Engine().(*validator.Validate); ok {
		v.RegisterTagNameFunc(func(f reflect.StructField) string {
			name, _, _ := strings.Cut(f.Tag.Get("json"), ",")
			if name == "" || name == "-" {
				return f.Name
			}
			return name
		})
	}
}

var tagRules = map[string]model.Rule{
	"required": model.RuleRequired,
	"max":      model.RuleTooLong,
	"min":      model.RuleTooShort,
	"email":    model.RuleFormat,
	"uuid":     model.RuleFormat,
	"url":      model.RuleFormat,
	"datetime": model.RuleFormat,
	"oneof":    model.RuleNotAllowed,
}

// inputError turns a binding error into InvalidFields (422) or ErrMalformed (400).
func inputError(err error) error {
	var fields model.InvalidFields
	if errors.As(err, &fields) {
		return err
	}
	var clientErr *model.Error
	if errors.As(err, &clientErr) {
		return err
	}
	var invalid validator.ValidationErrors
	if errors.As(err, &invalid) {
		fields = model.InvalidFields{}
		for _, fe := range invalid {
			rule, ok := tagRules[fe.Tag()]
			if !ok {
				rule = model.RuleInvalid
			}
			fields[fe.Field()] = rule
		}
		return fields
	}
	var typeErr *json.UnmarshalTypeError
	if errors.As(err, &typeErr) && typeErr.Field != "" {
		return model.InvalidFields{typeErr.Field: model.RuleType}
	}
	return fmt.Errorf("%w: %w", model.ErrMalformed, err)
}
