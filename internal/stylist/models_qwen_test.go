package stylist

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestModels_QwenImage(t *testing.T) {
	m, ok := Models["Qwen-Image"]
	require.True(t, ok, "Qwen-Image must be a stylist base")
	assert.Equal(t, "qwen_image_2.1-Q8_0", m.Model)
	assert.Equal(t, "euler", m.Sampler)
	assert.Equal(t, 20, m.Steps)
	assert.InDelta(t, 6.0, m.CFG, 1e-9)
	assert.True(t, Prose("Qwen-Image"), "Qwen-Image frames are written in prose")
}

func TestModels_QwenImageKeepsOtherBases(t *testing.T) {
	want := map[string]string{
		"Z-Image":    "z-image-turbo-fp8-aio",
		"Moss-Image": "moss_image_sft_bf16",
		"SDXL":       "juggernautXL_ragnarokBy",
		"Flux.2":     "flux-2-klein-4b",
		"Flux.1":     "flux1-dev-fp8",
	}
	for base, model := range want {
		assert.Equal(t, model, Models[base].Model, base)
	}
	assert.Len(t, Models, 6, "only the six shoot bases are in the table")
}
