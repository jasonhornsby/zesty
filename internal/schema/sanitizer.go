package schema

import (
	"fmt"
	"reflect"
	"strings"
	"time"
	"unicode"
)

// The sanitization logic for the schema

// SanitizeStruct takes a struct and sanitizes all the strings in the struct
func SanitizeStruct(v interface{}) error {
	val := reflect.ValueOf(v)

	if val.Kind() != reflect.Ptr {
		return fmt.Errorf("input must be a pointer, got %s", val.Kind())
	}

	val = val.Elem()

	if val.Kind() != reflect.Struct {
		return fmt.Errorf("input must be a pointer to a struct, got pointer to %s", val.Kind())
	}

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)

		if field.Kind() == reflect.Struct {
			// NOTE: Make sure to escape any pointer fields that are not custom

			// No need to sanitize time.Time fields
			if _, ok := field.Interface().(time.Time); ok {
				continue
			}

			if err := SanitizeStruct(field.Addr().Interface()); err != nil {
				return fmt.Errorf("Error sanitizing child struct: %w", err)
			}
			continue
		}
		if field.Kind() == reflect.String && field.CanSet() {
			cleaned := SanitizeString(field.String())
			field.SetString(cleaned)
		}
	}
	return nil
}

func SanitizeString(s string) string {
	// Trim whitespace
	s = strings.TrimSpace(s)

	// Remove non-breaking spaces and invisible shit
	s = strings.Map(func(r rune) rune {
		if unicode.IsGraphic(r) || unicode.IsSpace(r) {
			return r
		}
		return -1
	}, s)

	// Remove extra spaces
	parts := strings.Fields(s)
	s = strings.Join(parts, " ")

	return s
}

func SanitizeUrl(u string, baseUrl string) string {
	if strings.HasPrefix(u, "/") {
		return baseUrl + u
	}
	return u
}
