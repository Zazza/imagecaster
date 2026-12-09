package main

import (
	"context"
	"errors"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/Zazza/imagecaster/internal/stylist"
)

type snBrokenPromptPipes struct {
	snPresets
}

func (snBrokenPromptPipes) PresetPrompt(int64) (string, error) {
	return "", errors.New("prompt of the preset is unreadable")
}

func snFaceOnly() spPeople {
	return spPeople{list: []serverclient.Person{{Name: "test_face", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Identity: true}}}
}

func snStyleDB(t *testing.T, model, prompt string) (*preset.DB, *preset.Preset) {
	t.Helper()
	db, err := preset.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	pr := &preset.Preset{Name: "Window light", PresetType: "custom", Prompt: prompt, ModelName: model, Sampler: "euler", Steps: 35, CfgScale: 5}
	require.NoError(t, db.Create(pr))
	return db, pr
}

func TestStylistShoot_PresetPromptErrorIsReturned(t *testing.T) {
	db, pr := snStyleDB(t, stylist.Models["Moss-Image"].Model, "photo")
	q := &spQueue{}
	req := snReq("Женя", "", 0, true)
	req.NoLora, req.Preset = true, pr.ID

	_, err := stylistShoot(context.Background(), snFaceOnly(), snBrokenPromptPipes{snPresets{db: db}}, q, false, req)

	require.Error(t, err)
	assert.Contains(t, err.Error(), "prompt of the preset is unreadable")
	assert.Empty(t, q.jobs, "a style whose text could not be read must not be shot as tags")
}

func TestStylistShoot_StyleProseOnAModelOutsideProseBasesKeepsTheSubject(t *testing.T) {
	const model = "some-model-nobody-knows-Q4_K_M.gguf"
	if generation.ModelBase(model) != "" {
		t.Skip("the invented model turned out to be in the catalog")
	}
	proseStyle := "A close-up portrait of a woman sitting by a window in soft daylight. She wears a loose linen shirt and looks slightly past the camera. The room is quiet and the background falls out of focus."
	tagStyle := "close-up, 1woman, soft daylight, loose linen shirt, looking at viewer, depth of field"
	for _, tc := range []struct {
		name   string
		prompt string
		prose  bool
	}{
		{"a style written in prose", proseStyle, true},
		{"a style written as tags", tagStyle, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, pr := snStyleDB(t, model, tc.prompt)
			req := snReq("Женя", "", 0, true)
			req.NoLora, req.Preset, req.Appearance = true, pr.ID, "170 cm, slim build"
			q := &spQueue{}

			_, err := stylistShoot(context.Background(), snFaceOnly(), snBoth{snPresets{db: db}}, q, false, req)

			require.NoError(t, err)
			require.Len(t, q.jobs, 1)
			got := q.jobs[0].params.Prompt
			assert.Contains(t, got, "170 cm, slim build")
			if !tc.prose {
				assert.True(t, strings.HasPrefix(got, "facing camera, 170 cm, slim build"), "a tag style keeps the tag frame: %s", got)
				assert.NotContains(t, got, ". Wearing ")
				assert.NotContains(t, got, "a woman", "as before: the tag frame is written without the subject")
				return
			}
			assert.Contains(t, got, ". Wearing ", "the frame follows the style: prose")
			assert.NotContains(t, got, ", BREAK, ")
			assert.True(t, strings.HasPrefix(got, "An image of a woman, 170 cm, slim build"), "a prose frame needs the subject and the gender: %s", got)
		})
	}
}
