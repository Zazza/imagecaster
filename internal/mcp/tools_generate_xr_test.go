package mcp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/stylist"
)

func xrUnknownBasePreset(t *testing.T, e *pprEnv) *preset.Preset {
	t.Helper()
	m := stylist.Models["Z-Image"]
	p := &preset.Preset{Name: "custom", PresetType: "realism", Prompt: "photo", ModelName: "my_private_merge_v3.safetensors", Sampler: m.Sampler, Steps: m.Steps, CfgScale: m.CFG}
	require.NoError(t, e.db.Create(p))
	return p
}

func TestTools_GeneratePersonUnknownBaseXR(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name   string
		person string
	}{
		{"exact lora name is refused like the display name", "marina_test_moss"},
		{"lora without display name", "ivan_x"},
		{"display name needs a known base", "Марина"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			e := pprNewEnv(t, pnMarina(false, false))
			p := xrUnknownBasePreset(t, e)
			args := map[string]any{"preset_id": float64(p.ID), "seed": float64(3), "overrides": map[string]any{"person": map[string]any{"name": tt.person}}}

			out, err := styExec(e.srv, "generate", args)

			require.Error(t, err, out, "a LoRA must not reach a model the catalog does not know")
			assert.Contains(t, err.Error(), "нет LoRA для моделей этой генерации")
			assert.Zero(t, e.sd.calls())
			assert.Empty(t, e.sd.persons)
		})
	}
}
