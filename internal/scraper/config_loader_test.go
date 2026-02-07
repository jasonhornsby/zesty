package scraper

import (
	"path/filepath"
	"runtime"
	"testing"
)

// assertEqual fails the test if got != want, with a clear message.
func assertEqual[T comparable](t *testing.T, got, want T, msg string) {
	t.Helper()
	if got != want {
		t.Fatalf("%s: got %v, want %v", msg, got, want)
	}
}

func TestConfigLoader(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testDir := filepath.Dir(filename)
	configDir := filepath.Join(testDir, "test_configs")

	cm, err := NewConfigManager(configDir)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	config, ok := cm.GetConfig("bennetts-lane-jazz-club")
	if !ok {
		t.Fatal("Config not found: bennetts-lane-jazz-club")
	}

	assertEqual(t, config.Name, "Bennett's Lane Jazz Club", "config name")

	// Indexing fields
	assertEqual(t, len(config.Indexing.Fields), 1, "indexing fields count")
	assertEqual(t, config.Indexing.Fields[0].Name, "detail_url", "indexing field name")
	assertEqual(t, config.Indexing.Fields[0].Selector, ".event-detail-link", "indexing field selector")
	assertEqual(t, config.Indexing.Fields[0].Attr, "href", "indexing field attr")

	// Detail fields
	assertEqual(t, len(config.Detail.Fields), 8, "detail fields count")
}
