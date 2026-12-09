package config

import (
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

var genStateKeys = []string{
	"gen_preset_id", "gen_type_id", "gen_description", "gen_negative", "gen_desc_id",
	"gen_extra_prompt", "gen_extra_negative", "gen_mode", "gen_compound_preset_id",
	"gen_custom_steps", "gen_resolution_id", "gen_hires_profile_id", "gen_count",
	"gen_person", "gen_person_lora", "gen_face_swap",
}

var genStateKeyLine = regexp.MustCompile(`(?m)^\s+([a-z_]+):`)

func TestAllowedSettings_GeneratePageState(t *testing.T) {
	t.Parallel()
	for _, k := range genStateKeys {
		assert.True(t, AllowedSettings[k], "UpdateSettings drops %s: the Generate page will not keep it between pages and restarts", k)
	}
}

func TestAllowedSettings_GeneratePageStateListsEverySavedKey(t *testing.T) {
	t.Parallel()
	raw, err := os.ReadFile(filepath.Join("..", "..", "frontend", "src", "composables", "useGenStatePersistence.js"))
	require.NoError(t, err)
	source := string(raw)
	start := strings.Index(source, "function saveGenState()")
	end := strings.Index(source, "function selectPreset(")
	require.GreaterOrEqual(t, start, 0, "saveGenState not found")
	require.Greater(t, end, start, "saveGenState end not found")
	for _, m := range genStateKeyLine.FindAllStringSubmatch(source[start:end], -1) {
		assert.Contains(t, genStateKeys, m[1], "saveGenState sends %s: add it to genStateKeys and AllowedSettings", m[1])
	}
}
