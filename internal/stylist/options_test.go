package stylist

import (
	"testing"

	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/sd"
	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestBuildShootOptionsUsesInstalledCompatibleTargets(t *testing.T) {
	sdxl := Models["SDXL"].Model
	flux := Models["Flux.1"].Model
	person := []serverclient.Person{{Name: "example_sdxl", DisplayName: "Example", Base: "SDXL", Lora: "example_lora"}}
	presets := []preset.Preset{
		{ID: 1, Name: "Studio portrait", ModelName: sdxl, PresetType: "style"},
		{ID: 2, Name: "Wrong base", ModelName: flux, PresetType: "style"},
		{ID: 3, Name: "Skin effect", ModelName: sdxl, PresetType: "post_skin"},
		{ID: 4, Name: "Base effect", ModelName: sdxl, PresetType: "post"},
		{ID: 5, Name: "Missing model", ModelName: "missing_model", PresetType: "style"},
	}
	catalog := []sd.SDModel{{Name: sdxl, Title: sdxl}, {Name: flux, Title: flux}}
	options, err := BuildShootOptions(person, "Example", presets, nil, catalog, []sd.LoRA{{Name: "example_lora"}})
	require.NoError(t, err)
	ids := make([]string, 0, len(options))
	for _, option := range options {
		ids = append(ids, option.ID)
		assert.NotEmpty(t, option.Name)
	}
	assert.ElementsMatch(t, []string{"base:SDXL", "preset:1"}, ids)
}

func TestBuildShootOptionsRejectsUnknownPersonAndUnavailableModel(t *testing.T) {
	person := []serverclient.Person{{Name: "Example", Base: "SDXL", Lora: "example_lora"}}
	_, err := BuildShootOptions(person, "Unknown", nil, nil, nil, nil)
	assert.Error(t, err)
	options, err := BuildShootOptions(person, "Example", nil, nil, nil, nil)
	if err == nil {
		assert.Empty(t, options)
	}
	person[0].Lora = ""
	options, err = BuildShootOptions(person, "Example", nil, nil, []sd.SDModel{{Name: Models["SDXL"].Model}}, nil)
	if err == nil {
		assert.Empty(t, options)
	}
}

func TestBuildShootOptionsPipelinesNeedEveryModelAndPersonalLoRA(t *testing.T) {
	sdxl := Models["SDXL"].Model
	flux := Models["Flux.1"].Model
	person := []serverclient.Person{{Name: "Example", Base: "SDXL", Lora: "example_lora"}}
	presets := []preset.Preset{
		{ID: 1, Name: "Portrait", ModelName: sdxl},
		{ID: 2, Name: "Flux finish", ModelName: flux},
		{ID: 3, Name: "Unavailable", ModelName: "missing_model"},
	}
	pipes := []preset.CompoundPreset{
		{ID: 1, Name: "Compatible", Steps: []preset.CompoundPresetStep{{PresetID: 1}, {PresetID: 2}}},
		{ID: 2, Name: "No personal base", Steps: []preset.CompoundPresetStep{{PresetID: 2}}},
		{ID: 3, Name: "Missing step model", Steps: []preset.CompoundPresetStep{{PresetID: 1}, {PresetID: 3}}},
		{ID: 4, Name: "Missing step preset", Steps: []preset.CompoundPresetStep{{PresetID: 1}, {PresetID: 999}}},
		{ID: 5, Name: "Empty", Steps: []preset.CompoundPresetStep{}},
	}
	options, err := BuildShootOptions(person, "Example", presets, pipes, []sd.SDModel{{Name: sdxl}, {Name: flux}}, []sd.LoRA{{Name: "example_lora"}})
	require.NoError(t, err)
	var pipeIDs []string
	for _, option := range options {
		if len(option.ID) >= len("pipe:") && option.ID[:len("pipe:")] == "pipe:" {
			pipeIDs = append(pipeIDs, option.ID)
		}
	}
	assert.Equal(t, []string{"pipe:1"}, pipeIDs)
}

func TestBuildShootOptionsRequiresInstalledPresetLoRA(t *testing.T) {
	model := Models["SDXL"].Model
	people := []serverclient.Person{{Name: "Example", Base: "SDXL", Lora: "example_lora"}}
	presets := []preset.Preset{{ID: 1, Name: "Textured portrait", ModelName: model, Loras: `[{"name":"fabric_detail","weight":0.7}]`}}
	models := []sd.SDModel{{Name: model}}
	for _, installed := range []bool{false, true} {
		t.Run(map[bool]string{false: "missing", true: "installed"}[installed], func(t *testing.T) {
			loras := []sd.LoRA{{Name: "example_lora"}}
			if installed {
				loras = append(loras, sd.LoRA{Name: "fabric_detail"})
			}
			options, err := BuildShootOptions(people, "Example", presets, nil, models, loras)
			require.NoError(t, err)
			var ids []string
			for _, option := range options {
				ids = append(ids, option.ID)
			}
			if installed {
				assert.Contains(t, ids, "preset:1")
			} else {
				assert.NotContains(t, ids, "preset:1")
			}
		})
	}
}

func TestBuildShootOptionsUsesEffectiveStepLoRAOverrides(t *testing.T) {
	model := Models["SDXL"].Model
	people := []serverclient.Person{{Name: "Example", Base: "SDXL", Lora: "example_lora"}}
	presets := []preset.Preset{{ID: 1, Name: "Portrait", ModelName: model, Loras: `[{"name":"missing_preset_lora","weight":0.7}]`}}
	emptyOverride := `[]`
	missingOverride := `[{"name":"missing_override_lora","weight":0.7}]`
	installedOverride := `[{"name":"installed_override_lora","weight":0.7}]`
	pipes := []preset.CompoundPreset{
		{ID: 1, Name: "Inherits missing LoRA", Steps: []preset.CompoundPresetStep{{PresetID: 1}}},
		{ID: 2, Name: "Explicitly removes LoRAs", Steps: []preset.CompoundPresetStep{{PresetID: 1, Loras: &emptyOverride}}},
		{ID: 3, Name: "Missing override LoRA", Steps: []preset.CompoundPresetStep{{PresetID: 1, Loras: &missingOverride}}},
		{ID: 4, Name: "Installed override LoRA", Steps: []preset.CompoundPresetStep{{PresetID: 1, Loras: &installedOverride}}},
	}
	options, err := BuildShootOptions(people, "Example", presets, pipes, []sd.SDModel{{Name: model}}, []sd.LoRA{{Name: "example_lora"}, {Name: "installed_override_lora"}})
	require.NoError(t, err)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	assert.NotContains(t, ids, "preset:1")
	assert.NotContains(t, ids, "pipe:1")
	assert.Contains(t, ids, "pipe:2")
	assert.NotContains(t, ids, "pipe:3")
	assert.Contains(t, ids, "pipe:4")
}

func TestBuildShootOptionsAllowsServerManagedPersonalLoRA(t *testing.T) {
	model := Models["SDXL"].Model
	people := []serverclient.Person{{Name: "Example", Base: "SDXL", Lora: "example_personal"}}
	presets := []preset.Preset{{ID: 1, Name: "Personal portrait", ModelName: model, Loras: `[{"name":"example_personal","weight":0.8}]`}}
	options, err := BuildShootOptions(people, "Example", presets, nil, []sd.SDModel{{Name: model}}, nil)
	require.NoError(t, err)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	assert.Contains(t, ids, "base:SDXL")
	assert.Contains(t, ids, "preset:1")
}

func TestBuildShootOptionsPersonWithoutLoRAOffersEveryInstalledTarget(t *testing.T) {
	sdxl, moss, flux := Models["SDXL"].Model, Models["Moss-Image"].Model, Models["Flux.1"].Model
	people := []serverclient.Person{{Name: "face_only", DisplayName: "Женя", Base: "Z-Image", Lora: "", Identity: true}}
	presets := []preset.Preset{
		{ID: 1, Name: "XL portrait", ModelName: sdxl},
		{ID: 2, Name: "Moss look", ModelName: moss},
		{ID: 3, Name: "Flux look", ModelName: flux},
		{ID: 4, Name: "Skin effect", ModelName: sdxl, PresetType: "post_skin"},
	}
	pipes := []preset.CompoundPreset{
		{ID: 1, Name: "XL → Flux", Steps: []preset.CompoundPresetStep{{PresetID: 1}, {PresetID: 3}}},
		{ID: 2, Name: "Missing step model", Steps: []preset.CompoundPresetStep{{PresetID: 1}, {PresetID: 999}}},
	}
	models := []sd.SDModel{{Name: sdxl}, {Name: moss}, {Name: flux}, {Name: Models["Z-Image"].Model}}
	options, err := BuildShootOptions(people, "Женя", presets, pipes, models, nil)
	require.NoError(t, err)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	assert.ElementsMatch(t, []string{
		"base:SDXL", "base:Moss-Image", "base:Flux.1", "base:Z-Image",
		"preset:1", "preset:2", "preset:3",
		"pipe:1",
	}, ids)
}

func TestBuildShootOptionsPersonWithLoRAStaysOnTheirBases(t *testing.T) {
	sdxl, moss := Models["SDXL"].Model, Models["Moss-Image"].Model
	people := []serverclient.Person{
		{Name: "mar_sdxl", DisplayName: "Марина", Base: "SDXL", Lora: "mar_sdxl", Identity: true},
		{Name: "mar_moss", DisplayName: "Марина", Base: "Moss-Image", Lora: "mar_moss", Identity: false},
	}
	presets := []preset.Preset{
		{ID: 1, Name: "XL portrait", ModelName: sdxl},
		{ID: 2, Name: "Moss look", ModelName: moss},
		{ID: 3, Name: "Flux look", ModelName: Models["Flux.1"].Model},
	}
	models := []sd.SDModel{{Name: sdxl}, {Name: moss}, {Name: Models["Flux.1"].Model}}
	options, err := BuildShootOptions(people, "Марина", presets, nil, models, nil)
	require.NoError(t, err)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	assert.ElementsMatch(t, []string{"base:SDXL", "base:Moss-Image", "preset:1", "preset:2"}, ids)
}

func TestBuildShootOptionsPersonWithoutLoRAOffersStylesOnAnyCatalogModel(t *testing.T) {
	qwen, chroma, sdxl := "qwen_image_2.1-Q8_0.gguf", "Chroma1-HD.gguf", Models["SDXL"].Model
	people := []serverclient.Person{{Name: "face_only", DisplayName: "Женя", Base: "Z-Image", Lora: "", Identity: true}}
	presets := []preset.Preset{
		{ID: 1, Name: "Qwen look", ModelName: qwen},
		{ID: 2, Name: "Chroma look", ModelName: chroma},
		{ID: 3, Name: "XL look", ModelName: sdxl},
		{ID: 4, Name: "Not installed", ModelName: "not-installed-model.gguf"},
	}
	pipes := []preset.CompoundPreset{
		{ID: 1, Name: "Qwen → XL", Steps: []preset.CompoundPresetStep{{PresetID: 1}, {PresetID: 3}}},
	}
	models := []sd.SDModel{{Name: qwen}, {Name: chroma}, {Name: sdxl}, {Name: Models["Z-Image"].Model}}
	options, err := BuildShootOptions(people, "Женя", presets, pipes, models, nil)
	require.NoError(t, err)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	assert.Contains(t, ids, "preset:1", "a style on a model outside the shoot table")
	assert.Contains(t, ids, "preset:2")
	assert.Contains(t, ids, "preset:3")
	assert.NotContains(t, ids, "preset:4", "a style whose model is not installed")
	assert.Contains(t, ids, "pipe:1", "a workflow through a model outside the shoot table")
	assert.NotContains(t, ids, "base:Qwen-Image", "a bare model still needs the shoot table")
	assert.Contains(t, ids, "base:SDXL")
}

func TestBuildShootOptionsPersonWithoutLoRAOffersStylesOnModelsOutsideTheCatalog(t *testing.T) {
	const custom = "some-model-nobody-knows-Q4_K_M.gguf"
	if catalog, err := serverclient.LoadCatalog(); err == nil && catalog.FindSDModelOrVariant(custom) != nil {
		t.Skip("the invented model turned out to be in the catalog")
	}
	sdxl := Models["SDXL"].Model
	people := []serverclient.Person{{Name: "face_only", DisplayName: "Женя", Base: "Z-Image", Lora: "", Identity: true}}
	presets := []preset.Preset{
		{ID: 1, Name: "Custom look", ModelName: custom},
		{ID: 2, Name: "XL look", ModelName: sdxl},
		{ID: 3, Name: "Not installed", ModelName: "not-installed-model.safetensors"},
	}
	models := []sd.SDModel{{Name: custom}, {Name: sdxl}, {Name: Models["Z-Image"].Model}}
	options, err := BuildShootOptions(people, "Женя", presets, nil, models, nil)
	require.NoError(t, err)
	var ids []string
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	assert.Contains(t, ids, "preset:1", "a style on a model the catalog does not know, installed on the server")
	assert.Contains(t, ids, "preset:2")
	assert.NotContains(t, ids, "preset:3", "not installed")
	assert.NotContains(t, ids, "base:custom", "a bare model still needs the shoot table")

	withLora := []serverclient.Person{{Name: "mar", DisplayName: "Марина", Base: "SDXL", Lora: "mar_x", Identity: true}}
	options, err = BuildShootOptions(withLora, "Марина", presets, nil, models, nil)
	require.NoError(t, err)
	ids = ids[:0]
	for _, option := range options {
		ids = append(ids, option.ID)
	}
	assert.NotContains(t, ids, "preset:1", "with the LoRA on, a style on another model stays out")
	assert.Contains(t, ids, "preset:2")
}

func TestBuildShootOptionsLoRAOffOpensEverythingForAPersonWhoHasALoRA(t *testing.T) {
	sdxl := Models["SDXL"].Model
	const custom = "some-model-nobody-knows-Q4_K_M.gguf"
	if catalog, err := serverclient.LoadCatalog(); err == nil && catalog.FindSDModelOrVariant(custom) != nil {
		t.Skip("the invented model turned out to be in the catalog")
	}
	people := []serverclient.Person{
		{Name: "mar_sdxl", DisplayName: "Марина", Base: "SDXL", Lora: "mar_sdxl", Identity: true},
	}
	presets := []preset.Preset{
		{ID: 1, Name: "XL look", ModelName: sdxl},
		{ID: 2, Name: "Moss look", ModelName: Models["Moss-Image"].Model},
		{ID: 3, Name: "Custom look", ModelName: custom},
	}
	models := []sd.SDModel{{Name: sdxl}, {Name: Models["Moss-Image"].Model}, {Name: custom}}

	ids := func(opts []ShootOption) []string {
		out := make([]string, 0, len(opts))
		for _, o := range opts {
			out = append(out, o.ID)
		}
		return out
	}

	on, err := BuildShootOptions(people, "Марина", presets, nil, models, nil)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{"base:SDXL", "preset:1"}, ids(on), "LoRA on: the bases of the person's LoRA")

	off, err := BuildShootOptionsNoLora(people, "Марина", presets, nil, models, nil)
	require.NoError(t, err)
	assert.ElementsMatch(t, []string{
		"base:SDXL", "base:Moss-Image",
		"preset:1", "preset:2", "preset:3",
	}, ids(off), "LoRA off: every installed style on any model; bare models only those installed from the shoot table")

	noFace := []serverclient.Person{{Name: "mar_sdxl", DisplayName: "Марина", Base: "SDXL", Lora: "mar_sdxl"}}
	got, err := BuildShootOptionsNoLora(noFace, "Марина", presets, nil, models, nil)
	require.NoError(t, err, "a person without a face still has their LoRA: no error, the list is by the LoRA")
	assert.ElementsMatch(t, []string{"base:SDXL", "preset:1"}, ids(got))

	nothing := []serverclient.Person{{Name: "ghost", DisplayName: "Призрак", Base: "Z-Image"}}
	_, err = BuildShootOptionsNoLora(nothing, "Призрак", presets, nil, models, nil)
	require.Error(t, err, "no LoRA, no face: nothing can be applied")
}
