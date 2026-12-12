package validator

import (
	"bytes"
	"context"
	"errors"
	"net/mail"
	"reflect"
	"regexp"
	"strings"

	"github.com/go-playground/mold/v4"
	"github.com/go-playground/mold/v4/modifiers"
	"github.com/go-playground/validator/v10"
)

type ValidationError struct {
	Fields map[string][]string
}

func (e *ValidationError) Error() string { return "validation error" }

type CustomValidator struct {
	transform *mold.Transformer
	validator *validator.Validate
}

var (
	codePattern    = regexp.MustCompile(`^[\pL\pN][\pL\pN._/-]*$`)
	pointsPattern  = regexp.MustCompile(`^(0|[1-9][0-9]{0,3})(\.[0-9]{1,2})?$`)
	percentPattern = regexp.MustCompile(`^((0|[1-9][0-9]?)(\.[0-9]{1,2})?|100(\.0{1,2})?)$`)
)

func NewCustomValidator() *CustomValidator {
	v := validator.New(validator.WithTagNameFuncBlankOmit())
	v.RegisterTagNameFunc(func(field reflect.StructField) string {
		name, _, _ := strings.Cut(field.Tag.Get("json"), ",")
		if name == "-" {
			return ""
		}
		return name
	})
	_ = v.RegisterValidation("catalog_code", func(field validator.FieldLevel) bool {
		return codePattern.MatchString(field.Field().String())
	})
	_ = v.RegisterValidation("catalog_email", func(field validator.FieldLevel) bool {
		value := field.Field().String()
		address, err := mail.ParseAddress(value)
		return err == nil && address.Address == value
	})
	_ = v.RegisterValidation("plain_text", func(field validator.FieldLevel) bool {
		value := field.Field().String()
		return value != "" && !strings.ContainsRune(value, 0)
	})
	_ = v.RegisterValidation("max_points", func(field validator.FieldLevel) bool {
		value := field.Field().Bytes()
		return pointsPattern.Match(value) && len(bytes.Trim(value, "0.")) > 0
	})
	_ = v.RegisterValidation("points", func(field validator.FieldLevel) bool {
		return pointsPattern.Match(field.Field().Bytes())
	})
	_ = v.RegisterValidation("percent", func(field validator.FieldLevel) bool {
		return percentPattern.MatchString(field.Field().String())
	})
	return new(CustomValidator{transform: modifiers.New(), validator: v})
}

func (v *CustomValidator) Validate(input any) error {
	if err := v.transform.Struct(context.Background(), input); err != nil {
		return err
	}
	err := v.validator.Struct(input)
	violations, ok := errors.AsType[validator.ValidationErrors](err)
	if !ok {
		return err
	}
	t := reflect.TypeOf(input)
	for t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	fields := make(map[string][]string, len(violations))
	for _, violation := range violations {
		message := "is invalid"
		if field, ok := t.FieldByName(violation.StructField()); ok {
			if hint := field.Tag.Get("message"); hint != "" {
				message = hint
			}
		}
		_, name, _ := strings.Cut(violation.Namespace(), ".")
		fields[name] = append(fields[name], message)
	}
	return new(ValidationError{Fields: fields})
}
