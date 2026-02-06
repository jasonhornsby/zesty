package schema

import (
	"reflect"
	"testing"
)

func TestSanitizeStruct(t *testing.T) {
	type TestStruct struct {
		Name    string
		Email   string
		Address string
	}

	input := TestStruct{
		Name:    " John Doe ",
		Email:   " john.doe@example.com ",
		Address: " 123 Main St\t\nNew York, NY 10001 ",
	}

	expected := TestStruct{
		Name:    "John Doe",
		Email:   "john.doe@example.com",
		Address: "123 Main St New York, NY 10001",
	}

	if err := SanitizeStruct(&input); err != nil {
		t.Fatalf("Error sanitizing struct: %v", err)
	}

	if !reflect.DeepEqual(input, expected) {
		t.Errorf("Sanitized struct does not match expected. Got: %+v, Expected: %+v", input, expected)
	}
}
