package main

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/serverclient"
)

func zhenyaCards() []serverclient.Person {
	return []serverclient.Person{
		{Name: "test_woman_z", Lora: "test_woman_z", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Trigger: "test_woman_woman", Identity: true},
		{Name: "test_woman_flux", Lora: "test_woman_flux", Base: "Flux.1", DisplayName: "Женя", Gender: "woman", Identity: false},
	}
}

func TestSourcePersonNoLora_TargetsWithoutLora(t *testing.T) {
	for _, tc := range []struct {
		name, base, wantBase string
		faceSwap             bool
	}{
		{name: "automatic base is the first supported card", wantBase: "Z-Image"},
		{name: "chosen base", base: "Flux.1", wantBase: "Flux.1"},
		{name: "face swap asked", wantBase: "Z-Image", faceSwap: true},
		{name: "chosen base and face swap", base: "Flux.1", wantBase: "Flux.1", faceSwap: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := sourceTestRequest(t)
			req.Person, req.Base, req.FaceSwap, req.NoLora = "Женя", tc.base, tc.faceSwap, true
			var err error
			req.target, err = resolveSourcePerson(zhenyaCards(), req)
			require.NoError(t, err)
			require.NotNil(t, req.target)
			assert.True(t, req.target.noLora)
			assert.Empty(t, req.target.lora)
			assert.Equal(t, tc.wantBase, req.target.base)
			q := &spQueue{}
			_, err = enqueueSourceVariants(newLsStore(), q, sourceTestSession(), false, req)
			require.NoError(t, err)
			require.Len(t, q.jobs, len(req.Instructions))
			for _, job := range q.jobs {
				p := job.params
				assert.Equal(t, "test_woman_z", p.Person, "the card with the face")
				assert.Equal(t, tc.wantBase, p.Base)
				assert.NotContains(t, p.Prompt, "<lora:")
				assert.NotContains(t, p.Prompt, "test_woman_woman")
				assert.False(t, p.FacePass)
				assert.Equal(t, tc.faceSwap, p.FaceSwap)
				if tc.faceSwap {
					assert.Equal(t, "test_woman_z", p.FaceSwapName)
				} else {
					assert.Empty(t, p.FaceSwapName)
				}
			}
		})
	}
}

func TestSourcePersonNoLora_OffKeepsTheLoraPath(t *testing.T) {
	req := sourceTestRequest(t)
	req.Person = "Женя"
	var err error
	req.target, err = resolveSourcePerson(zhenyaCards(), req)
	require.NoError(t, err)
	assert.False(t, req.target.noLora)
	q := &spQueue{}
	_, err = enqueueSourceVariants(newLsStore(), q, sourceTestSession(), false, req)
	require.NoError(t, err)
	for _, job := range q.jobs {
		assert.Contains(t, job.params.Prompt, "<lora:test_woman_z:1>")
		assert.True(t, job.params.FacePass)
	}
}

func TestSourcePersonNoLora_FaceOnlyPerson(t *testing.T) {
	all := []serverclient.Person{{Name: "test_woman_face", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Identity: true}}
	req := sourceTestRequest(t)
	req.Person, req.NoLora, req.FaceSwap = "Женя", true, true
	var err error
	req.target, err = resolveSourcePerson(all, req)
	require.NoError(t, err)
	assert.True(t, req.target.noLora)
	assert.Equal(t, "Z-Image", req.target.base)
}

func TestSourcePersonNoLora_RequiresAFace(t *testing.T) {
	req := sourceTestRequest(t)
	req.Person, req.NoLora = "Женя", true
	_, err := resolveSourcePerson([]serverclient.Person{{Name: "test_woman_z", Lora: "test_woman_z", Base: "Z-Image", DisplayName: "Женя", Identity: false}}, req)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "уточнения лица")
	q, sessions := &spQueue{}, sourceTestSession()
	_, err = enqueueSourceVariants(newLsStore(), q, sessions, false, req)
	require.Error(t, err)
	assert.Zero(t, sessions.imports)
	assert.Empty(t, q.jobs)
}

func TestSourcePersonNoLora_FaceOnUnsupportedModelIsAnErrorNotAPanic(t *testing.T) {
	req := sourceTestRequest(t)
	req.Person, req.NoLora = "Женя", true
	all := []serverclient.Person{{Name: "test_woman_qwen", Base: "Qwen-Image", DisplayName: "Женя", Gender: "woman", Identity: true}}
	target, err := resolveSourcePerson(all, req)
	require.Error(t, err, "no card on a model the Stylist can shoot")
	assert.Nil(t, target)
}

func TestStylistSourceShootRequest_NoLoraJSON(t *testing.T) {
	var req StylistSourceShootRequest
	require.NoError(t, json.Unmarshal([]byte(`{"person":"Женя","no_lora":true,"face_swap":true}`), &req))
	assert.True(t, req.NoLora)
	assert.Equal(t, "Женя", req.Person)
	raw, err := json.Marshal(StylistSourceShootRequest{Person: "Женя"})
	require.NoError(t, err)
	assert.NotContains(t, string(raw), "no_lora", "the old pages keep sending requests without the key")
}
