package generation

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"

	"github.com/Zazza/imagecaster/internal/serverclient"
)

// TestMain gives every test a stable catalog: the shipped one plus the
// caption-only vision model the planner replacement logic is defined
// against — the shipped catalog no longer carries such an entry.
func TestMain(m *testing.M) {
	if data, err := os.ReadFile(filepath.Join("..", "serverclient", "catalog.json")); err == nil {
		var catalog map[string]any
		if json.Unmarshal(data, &catalog) == nil {
			vision, _ := catalog["llm_vision"].([]any)
			catalog["llm_vision"] = append(vision, map[string]any{
				"name":           plannerCaptionModel,
				"description":    "Specialized photo captioning model; use a text model for shoot planning",
				"description_ru": "Специализированная модель описания фото; для плана съёмки используется текстовая модель",
				"size_gb":        5.8,
				"caption_only":   true,
			})
			if updated, err := json.Marshal(catalog); err == nil {
				serverclient.OverrideCatalogForTest(updated)
			}
		}
	}
	os.Exit(m.Run())
}
