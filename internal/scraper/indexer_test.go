package scraper

import (
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"testing"
	"zest/internal/schema"
)

func TestGenericIndexer_Index_BennetsLane(t *testing.T) {
	_, filename, _, _ := runtime.Caller(0)
	testDir := filepath.Dir(filename)

	configDir := filepath.Join(testDir, "..", "..", "configs")
	cm, err := NewConfigManager(configDir)
	if err != nil {
		t.Fatalf("Failed to create config manager: %v", err)
	}

	config, ok := cm.GetConfig("bennetts-lane-jazz-club")
	if !ok {
		t.Fatal("Config bennetts-lane-jazz-club not found")
	}

	htmlPath := filepath.Join(testDir, "test_data", "bennets_lane_index.html")
	html, err := os.ReadFile(htmlPath)
	if err != nil {
		t.Fatalf("Failed to read test HTML: %v", err)
	}

	indexer := NewGenericIndexer(schema.NewDataValidator())
	result, err := indexer.Index(string(html), config)
	if err != nil {
		t.Fatalf("Index failed: %v", err)
	}

	items := result.Items
	assertEqual(t, len(items), 12, "number of indexed items")

	first := items[0]
	assertEqual(t, strings.TrimSpace(first.Name), "Samuel Blaser Trio", "first item name")
	assertEqual(t, first.URL, "https://thejazzlab.com.au/event/samuel-blaser-trio/", "first item URL")

	second := items[1]
	// Normalize whitespace (HTML has newlines/spaces between lines)
	secondNameNorm := strings.TrimSpace(strings.Join(strings.Fields(second.Name), " "))
	if secondNameNorm != "Transients+: Dasika/Carbo/Beck/Keller" {
		t.Errorf("second item name: got %q", second.Name)
	}
	assertEqual(t, second.URL, "https://thejazzlab.com.au/event/transients-dasika-carbo-beck-keller-2/", "second item URL")

	last := items[len(items)-1]
	assertEqual(t, strings.TrimSpace(last.Name), "Somi (USA)", "last item name")
	assertEqual(t, last.URL, "https://thejazzlab.com.au/event/somi-usa/", "last item URL")

	nextURL := result.NextUrl
	if nextURL == "" || nextURL == "NO_NEXT_URL" {
		t.Fatalf("expected next page URL, got %q", nextURL)
	}
	if !strings.Contains(nextURL, "page/2") {
		t.Errorf("next URL should contain page/2: %s", nextURL)
	}
	if !strings.Contains(nextURL, "thejazzlab.com.au") {
		t.Errorf("next URL should contain thejazzlab.com.au: %s", nextURL)
	}
}
