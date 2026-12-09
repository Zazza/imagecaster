package people

import (
	"testing"

	"github.com/stretchr/testify/assert"

	"github.com/Zazza/imagecaster/internal/serverclient"
)

func TestKey(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		p    serverclient.Person
		want string
	}{
		{"display name", serverclient.Person{Name: "marina_test", DisplayName: "Марина"}, "Марина"},
		{"no display name", serverclient.Person{Name: "anna"}, "anna"},
		{"trimmed", serverclient.Person{Name: "marina_test", DisplayName: "  Марина \t"}, "Марина"},
		{"spaces only", serverclient.Person{Name: "anna", DisplayName: "   "}, "anna"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, Key(tt.p))
		})
	}
}

func displayPeople() []serverclient.Person {
	return []serverclient.Person{
		{Name: "marina_test", Lora: "marina_test", DisplayName: "Марина", Base: ""},
		{Name: "marina_test_moss", Lora: "marina_test_moss", DisplayName: " Марина ", Base: "Moss-Image", Identity: true},
		{Name: "marina_test_flux1", Lora: "marina_test_flux1", DisplayName: "Марина", Base: "Flux.1", Identity: true},
		{Name: "anna", Lora: "anna", Base: "Z-Image", Identity: true},
		{Name: "olga_sdxl", Lora: "olga_sdxl", DisplayName: "Ольга", Base: "SDXL"},
		{Name: "pending", DisplayName: "Женя", Base: "Z-Image", Identity: true},
	}
}

func TestLorasByBase(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name string
		list []serverclient.Person
		key  string
		want map[string]string
	}{
		{"several loras, empty base is Z-Image, trimmed", displayPeople(), "Марина", map[string]string{
			"Z-Image":    "marina_test",
			"Moss-Image": "marina_test_moss",
			"Flux.1":     "marina_test_flux1",
		}},
		{"lora without name keyed by its name", displayPeople(), "anna", map[string]string{"Z-Image": "anna"}},
		{"lora name not selectable when it has display name", displayPeople(), "marina_test", nil},
		{"single", displayPeople(), "Ольга", map[string]string{"SDXL": "olga_sdxl"}},
		{"person without LoRA has no loras", displayPeople(), "Женя", nil},
		{"no match", displayPeople(), "Мария", nil},
		{"empty list", nil, "Марина", nil},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			got := LorasByBase(tt.list, tt.key)
			if tt.want == nil {
				assert.Empty(t, got)
				return
			}
			assert.Equal(t, tt.want, got)
		})
	}
}

func TestFaceSwapName(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name  string
		list  []serverclient.Person
		key   string
		bases []string
		want  string
	}{
		{"first base has no identity, second has", displayPeople(), "Марина", []string{"Z-Image", "SDXL", "Flux.1"}, "marina_test_flux1"},
		{"order of bases decides", displayPeople(), "Марина", []string{"Flux.1", "Moss-Image"}, "marina_test_flux1"},
		{"order of bases decides reversed", displayPeople(), "Марина", []string{"Moss-Image", "Flux.1"}, "marina_test_moss"},
		{"no identity on matching bases falls back to any face of the person", displayPeople(), "Марина", []string{"Z-Image", "SDXL"}, "marina_test_moss"},
		{"lora without name", displayPeople(), "anna", []string{"Z-Image"}, "anna"},
		{"identity lora but base not in steps falls back to it", displayPeople(), "anna", []string{"SDXL"}, "anna"},
		{"no identity at all", displayPeople(), "Ольга", []string{"SDXL"}, ""},
		{"no match", displayPeople(), "Мария", []string{"Z-Image"}, ""},
		{"no bases", displayPeople(), "Марина", nil, "marina_test_moss"},
		{"person without LoRA", displayPeople(), "Женя", []string{"Z-Image", "Moss-Image"}, "pending"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, tt.want, FaceSwapName(tt.list, tt.key, tt.bases))
		})
	}
}
