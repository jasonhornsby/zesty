package schema

import (
	"fmt"
	"reflect"
	"time"

	"github.com/go-playground/validator"
)

// The validation logic for the schema

type Validator interface {
	Validate(any) error
}

type ValidationError struct {
	Field   string `json:"field"`
	Value   any    `json:"value"`
	Tag     string `json:"tag"`
	Param   string `json:"param"`
	Message string `json:"message"`
}

type DataValidator struct {
	validate *validator.Validate
}

func NewDataValidator() *DataValidator {
	v := validator.New()

	v.RegisterTagNameFunc(func(fld reflect.StructField) string {
		return fld.Tag.Get("json")
	})

	// Register Custom Validation: is-future
	v.RegisterValidation("is-future", func(fl validator.FieldLevel) bool {
		date, ok := fl.Field().Interface().(time.Time)
		if !ok {
			return false
		}
		return date.After(time.Now())
	})

	// TODO: I can add possible date validations here

	return &DataValidator{validate: v}
}

// Validate sanitizes the struct and then runs validation rules
func (dv *DataValidator) Validate(s any) []ValidationError {
	err := SanitizeStruct(s)
	if err != nil {
		return []ValidationError{
			{
				Field:   "root",
				Value:   s,
				Tag:     "sanitize",
				Param:   "sanitize",
				Message: err.Error(),
			},
		}
	}

	// 2. Run validation
	err = dv.validate.Struct(s)
	if err == nil {
		return nil
	}

	// 3. Transform complex validator errors into our flat ValidationError slice
	var errors []ValidationError
	if ve, ok := err.(validator.ValidationErrors); ok {
		for _, e := range ve {
			errors = append(errors, ValidationError{
				Field:   e.Field(),
				Value:   e.Value(),
				Tag:     e.ActualTag(),
				Param:   e.Param(),
				Message: fmt.Sprintf("Field '%s' failed on the '%s' tag", e.Field(), e.ActualTag()),
			})
		}
	}
	return errors
}
