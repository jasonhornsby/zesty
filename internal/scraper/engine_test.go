package scraper

import (
	"os"
	"path/filepath"
	"runtime"
	"testing"
	"zest/internal/schema"
)

func TestGenericEngine_Parse(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testDir := filepath.Dir(filename)

	s := storageWithConfig(t, bennettsLaneConfig())
	defer s.Close()

	cm, err := NewConfigManager(s)
	if err != nil {
		t.Fatalf("Failed to load config: %v", err)
	}
	config, ok := cm.GetConfig("bennetts-lane-jazz-club")
	if !ok {
		t.Fatal("Config bennetts-lane-jazz-club not found")
	}

	ge := NewGenericEngine(schema.NewDataValidator())
	filePath := filepath.Join(testDir, "test_data/bennets_lane.html")
	html, err := os.ReadFile(filePath)
	if err != nil {
		t.Fatalf("Failed to read test file: %v", err)
	}

	rawVal, err := ge.Parse(string(html), config)
	if err != nil {
		t.Fatalf("Failed to parse HTML: %v", err)
	}

	val := rawVal.(*schema.EventSchema)
	assertEqual(t, val.Title, "The Radiohead Project", "title")
}
