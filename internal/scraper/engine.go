package scraper

import (
	"fmt"
	"reflect"
	"regexp"
	"strconv"
	"strings"
	"time"
	"zest/internal/schema"

	"github.com/PuerkitoBio/goquery"
	"github.com/itlightning/dateparse"
)

type GenericEngine struct {
	validator *schema.DataValidator
}

func NewGenericEngine(dv *schema.DataValidator) *GenericEngine {
	return &GenericEngine{validator: dv}
}

func (ge *GenericEngine) Parse(html string, cfg SiteConfig) (any, error) {
	modelFunc, ok := schema.ModelRegistry[cfg.TargetModel]
	if !ok {
		return nil, fmt.Errorf("model not found: %s", cfg.TargetModel)
	}
	model := modelFunc()

	// Load document
	doc, err := goquery.NewDocumentFromReader(strings.NewReader(html))
	if err != nil {
		return nil, fmt.Errorf("failed to load document: %w", err)
	}

	selection := doc.Selection
	if cfg.Indexing.EntrySelector != "" {
		selection = selection.Find(cfg.Indexing.EntrySelector)
	}

	// TODO: Add indexing parsing

	rawDataMap := make(map[string]string)
	for _, field := range cfg.Detail.Fields {
		extracted, err := ge.extractField(selection, field)
		if err != nil {
			// TODO: Allow optional fields
			return nil, fmt.Errorf("failed to extract field: %w", err)
		}
		if extracted == "" && field.Default != "" {
			extracted = field.Default
		}
		rawDataMap[field.Name] = extracted
	}

	if err := ge.hydrateField(model, rawDataMap); err != nil {
		return nil, fmt.Errorf("failed to hydrate model: %w", err)
	}

	errs := ge.validator.Validate(model)
	if len(errs) > 0 {
		return nil, fmt.Errorf("validation errors: %v", errs)
	}

	return model, nil
}

func (ge *GenericEngine) extractField(s *goquery.Selection, f FieldConfig) (string, error) {
	target := s.Find(f.Selector)

	var res string
	if f.Attr != "" {
		res, _ = target.Attr(f.Attr)
	} else {
		res = target.Text()
	}

	if f.Regex != "" {
		re, err := regexp.Compile(f.Regex)
		if err != nil {
			return "", fmt.Errorf("failed to compile regex: %w", err)
		}
		matches := re.FindStringSubmatch(res)
		if len(matches) > 1 {
			res = matches[1]
		}
	}

	// Normalize whitespace (collapse newlines and multiple spaces to single space)
	res = strings.Join(strings.Fields(res), " ")
	return strings.TrimSpace(res), nil
}

func (ge *GenericEngine) hydrateField(model any, data map[string]string) error {
	val := reflect.ValueOf(model).Elem()
	typ := val.Type()

	for i := 0; i < val.NumField(); i++ {
		field := val.Field(i)
		structField := typ.Field(i)

		fieldName := structField.Tag.Get("json")
		rawValue, exists := data[fieldName]
		if !exists {
			continue
		}
		if err := ge.setField(field, rawValue); err != nil {
			return fmt.Errorf("failed to set field %s: %w", fieldName, err)
		}
	}
	return nil
}

func (ge *GenericEngine) setField(field reflect.Value, value string) error {
	if value == "" {
		return nil
	}

	fieldType := field.Type()
	// TODO: Handle nested objects

	switch fieldType.Kind() {
	case reflect.String:
		field.SetString(value)
	case reflect.Float64:
		cleanVal := strings.NewReplacer("$", "", ",", "").Replace(value)
		f, err := strconv.ParseFloat(cleanVal, 64)
		if err != nil {
			return fmt.Errorf("failed to parse float: %w", err)
		}
		field.SetFloat(f)
	case reflect.Int:
		cleanVal := strings.NewReplacer("$", "", ",", "").Replace(value)
		i, err := strconv.Atoi(cleanVal)
		if err != nil {
			return fmt.Errorf("failed to parse int: %w", err)
		}
		field.SetInt(int64(i))
	case reflect.Struct:
		if field.Type() == reflect.TypeOf(time.Time{}) {
			// Hmm timezones are a pain... Check this later
			t, err := normalizeDateTime(value)
			if err != nil {
				return fmt.Errorf("failed to parse time: %w", err)
			}
			field.Set(reflect.ValueOf(t))
		}
	}
	return nil
}

func normalizeDateTime(value string) (time.Time, error) {
	// try using dateparse directly
	t, err := dateparse.ParseAny(value)
	if err == nil {
		return t, nil
	}
	// This loop and try seems really inefficient... but it's a fallback for now
	customFormats := []string{
		"Monday, January 2, 2006 @ 3:04 pm",
	}
	for _, format := range customFormats {
		t, err := time.Parse(format, value)
		if err == nil {
			return t, nil
		}
	}
	return time.Time{}, fmt.Errorf("failed to parse time: %w", err)
}
