package schema

import (
	"testing"
	"time"
)

// Helper to create a valid EventSchema for testing
func validEvent() *EventSchema {
	price := 25.0
	return &EventSchema{
		ID:           "550e8400-e29b-41d4-a716-446655440000",
		SourceURL:    "https://example.com/event/123",
		Title:        "Test Event Title",
		Description:  "This is a test event description.",
		VenueName:    "Test Venue",
		VenueAddress: "123 Test Street",
		VenueCity:    "Test City",
		Price:        &price,
		ScrapedAt:    time.Now(),
		Version:      1,
	}
}

// Helper to check if a specific field error exists
func hasFieldError(errs []ValidationError, field string) bool {
	for _, e := range errs {
		if e.Field == field {
			return true
		}
	}
	return false
}

func TestDataValidator_ValidEvent(t *testing.T) {
	dv := NewDataValidator()
	event := validEvent()

	errs := dv.Validate(event)

	if len(errs) > 0 {
		t.Errorf("Expected no validation errors for valid event, got: %+v", errs)
	}
}

func TestDataValidator_InvalidEventReturnsErrors(t *testing.T) {
	dv := NewDataValidator()
	event := validEvent()
	event.Title = "" // Make it invalid

	errs := dv.Validate(event)

	if len(errs) == 0 {
		t.Error("Expected validation errors for invalid event, got none")
	}

	// Verify error structure is populated correctly
	if errs[0].Field == "" {
		t.Error("ValidationError.Field should be populated")
	}
	if errs[0].Message == "" {
		t.Error("ValidationError.Message should be populated")
	}
}

func TestDataValidator_UsesJSONTagForFieldNames(t *testing.T) {
	dv := NewDataValidator()
	event := validEvent()
	event.SourceURL = "" // Invalid - field has json tag "source_url"

	errs := dv.Validate(event)

	// Should use JSON tag name, not Go struct field name
	if !hasFieldError(errs, "source_url") {
		t.Errorf("Expected field name 'source_url' (from json tag), got: %+v", errs)
	}
}

func TestDataValidator_SanitizesBeforeValidating(t *testing.T) {
	dv := NewDataValidator()
	event := validEvent()
	event.Title = "  Valid Title  " // Has whitespace that should be trimmed

	errs := dv.Validate(event)

	// Should pass validation after sanitization
	if len(errs) > 0 {
		t.Errorf("Expected sanitization to clean input before validation, got errors: %+v", errs)
	}

	// Verify the struct was actually sanitized
	if event.Title != "Valid Title" {
		t.Errorf("Expected title to be sanitized to %q, got %q", "Valid Title", event.Title)
	}
}

func TestDataValidator_SanitizationCollapsesSpaces(t *testing.T) {
	dv := NewDataValidator()
	event := validEvent()
	event.Title = "Multiple    Spaces   Here"

	_ = dv.Validate(event)

	if event.Title != "Multiple Spaces Here" {
		t.Errorf("Expected multiple spaces to be collapsed, got %q", event.Title)
	}
}

func TestDataValidator_SanitizationFailure(t *testing.T) {
	dv := NewDataValidator()

	// Pass a non-pointer to trigger sanitization error
	event := EventSchema{
		ID:        "550e8400-e29b-41d4-a716-446655440000",
		SourceURL: "https://example.com",
		Title:     "Test",
	}

	errs := dv.Validate(event) // Note: not a pointer

	if len(errs) == 0 {
		t.Fatal("Expected sanitization error for non-pointer input")
	}

	if !hasFieldError(errs, "root") {
		t.Errorf("Expected 'root' field error for sanitization failure, got: %+v", errs)
	}

	if errs[0].Tag != "sanitize" {
		t.Errorf("Expected tag 'sanitize' for sanitization failure, got: %s", errs[0].Tag)
	}
}

func TestDataValidator_CollectsMultipleErrors(t *testing.T) {
	dv := NewDataValidator()
	event := validEvent()
	event.Title = ""       // Invalid
	event.Description = "" // Invalid
	event.VenueName = ""   // Invalid

	errs := dv.Validate(event)

	if len(errs) < 3 {
		t.Errorf("Expected at least 3 validation errors, got %d: %+v", len(errs), errs)
	}

	// Verify each invalid field has an error
	for _, field := range []string{"title", "description", "venue_name"} {
		if !hasFieldError(errs, field) {
			t.Errorf("Expected error for field %q, not found in: %+v", field, errs)
		}
	}
}
