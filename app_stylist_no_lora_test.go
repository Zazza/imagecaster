package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/Zazza/imagecaster/internal/stylist"
)

type snPresets struct {
	db *preset.DB
}

func (p snPresets) PresetModel(id int64) (string, string, error) {
	pr, err := p.db.Get(id)
	if err != nil {
		return "", "", err
	}
	return pr.Name, pr.ModelName, nil
}

func (p snPresets) PipelineModels(id int64) (string, []string, error) {
	name, models, err := p.db.CompoundStepModels(id)
	if err != nil {
		return "", nil, err
	}
	return name, models, nil
}

func (p snPresets) PresetPrompt(id int64) (string, error) {
	pr, err := p.db.Get(id)
	if err != nil {
		return "", err
	}
	return pr.Prompt, nil
}

type snBoth struct {
	snPresets
}

func TestStylistShoot_NoLora(t *testing.T) {
	faceOnly := spPeople{list: []serverclient.Person{{Name: "face_only", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Identity: true}}}
	withLora := snMarina(true, false)

	t.Run("base without a LoRA of the person", func(t *testing.T) {
		req := snReq("Марина", "SDXL", 0, true)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), withLora, snPipesAll(), q, false, req)
		require.NoError(t, err)
		require.Len(t, q.jobs, 1)
		p := q.jobs[0].params
		assert.Equal(t, "marina_test", p.Person)
		assert.Equal(t, "SDXL", p.Base)
		assert.Equal(t, stylist.Models["SDXL"].Model, p.Model)
		assert.NotContains(t, p.Prompt, "<lora:")
		assert.Empty(t, p.PersonLora)
		assert.Empty(t, p.PersonLoras)
		assert.True(t, p.FaceSwap)
		assert.Equal(t, "marina_test", p.FaceSwapName)
	})

	t.Run("person with a face only", func(t *testing.T) {
		req := snReq("Женя", "", 0, true)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), faceOnly, snPipesAll(), q, false, req)
		require.NoError(t, err)
		require.Len(t, q.jobs, 1)
		p := q.jobs[0].params
		assert.Equal(t, "face_only", p.Person)
		assert.Equal(t, "Z-Image", p.Base)
		assert.NotContains(t, p.Prompt, "<lora:")
		assert.True(t, p.FaceSwap)
		assert.Equal(t, "face_only", p.FaceSwapName)
	})

	t.Run("person with a face only needs the face swap", func(t *testing.T) {
		req := snReq("Женя", "", 0, false)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), faceOnly, snPipesAll(), q, false, req)
		require.NoError(t, err)
		p := q.jobs[0].params
		assert.False(t, p.FaceSwap)
		assert.Empty(t, p.FaceSwapName)
	})

	t.Run("the LoRA is still required without the flag", func(t *testing.T) {
		req := snReq("Марина", "SDXL", 0, true)
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), withLora, snPipesAll(), q, false, req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "нет LoRA для SDXL")
		assert.Empty(t, q.jobs)

		q = &spQueue{}
		_, err = stylistShoot(context.Background(), faceOnly, snPipesAll(), q, false, snReq("Женя", "", 0, true))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "LoRA")
		assert.Empty(t, q.jobs)
	})

	t.Run("pipeline with no LoRA on its steps", func(t *testing.T) {
		req := snReq("Марина", "", 8, true)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), withLora, snPipesAll(), q, false, req)
		require.NoError(t, err)
		p := q.jobs[0].params
		assert.Equal(t, int64(8), p.Pipeline)
		assert.Empty(t, p.PersonLoras)
		assert.True(t, p.FaceSwap)
		assert.Equal(t, "marina_test", p.FaceSwapName)
	})

	t.Run("preset on a model the person was not trained for", func(t *testing.T) {
		db, err := preset.Open(":memory:")
		require.NoError(t, err)
		t.Cleanup(func() { db.Close() })
		pr := &preset.Preset{Name: "Moss look", PresetType: "realism", Prompt: "photo", ModelName: stylist.Models["Moss-Image"].Model, Sampler: "euler", Steps: 8, CfgScale: 1}
		require.NoError(t, db.Create(pr))
		pipes := snBoth{snPresets{db: db}}

		req := snReq("Марина", "", 0, true)
		req.NoLora, req.Preset = true, pr.ID
		q := &spQueue{}
		_, err = stylistShoot(context.Background(), withLora, pipes, q, false, req)
		require.NoError(t, err)
		p := q.jobs[0].params
		assert.Equal(t, pr.ID, p.Preset)
		assert.Equal(t, "Moss-Image", p.Base)
		assert.Empty(t, p.PersonLora)
		assert.True(t, p.FaceSwap)
	})

	t.Run("face pass is off without the LoRA", func(t *testing.T) {
		req := snReq("Марина", "SDXL", 0, true)
		req.NoLora, req.FacePass = true, true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), withLora, snPipesAll(), q, false, req)
		require.NoError(t, err)
		assert.False(t, q.jobs[0].params.FacePass)
	})

	t.Run("a person without a LoRA gets a message of their own", func(t *testing.T) {
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), faceOnly, snPipesAll(), q, false, snReq("Женя", "", 0, true))
		require.Error(t, err)
		assert.Contains(t, err.Error(), "нет LoRA")
		assert.Contains(t, err.Error(), "Применять LoRA")
		assert.NotContains(t, err.Error(), "съёмка умеет только")
		assert.Empty(t, q.jobs)
	})

	t.Run("the face swap needs a face", func(t *testing.T) {
		noFace := spPeople{list: []serverclient.Person{{Name: "ghost", Base: "Z-Image", DisplayName: "Призрак", Gender: "person"}}}
		for _, target := range []StylistShootRequest{snReq("Призрак", "Z-Image", 0, true), snReq("Призрак", "", 8, true)} {
			target.NoLora = true
			q := &spQueue{}
			_, err := stylistShoot(context.Background(), noFace, snPipesAll(), q, false, target)
			require.Error(t, err, "pipeline %d", target.Pipeline)
			assert.Contains(t, err.Error(), "нет лица для подмены")
			assert.Empty(t, q.jobs)
		}
	})

	t.Run("base is not given: the card with the face wins", func(t *testing.T) {
		two := spPeople{list: []serverclient.Person{
			{Name: "zhenya_moss", Base: "Moss-Image", DisplayName: "Женя", Gender: "woman", Lora: "zhenya_moss"},
			{Name: "zhenya_z", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Identity: true},
		}}
		req := snReq("Женя", "", 0, true)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), two, snPipesAll(), q, false, req)
		require.NoError(t, err)
		p := q.jobs[0].params
		assert.Equal(t, "Z-Image", p.Base)
		assert.Equal(t, "zhenya_z", p.FaceSwapName)
		assert.Empty(t, p.PersonLora)
	})

	t.Run("base is not given: an unsupported card is skipped", func(t *testing.T) {
		two := spPeople{list: []serverclient.Person{
			{Name: "zhenya_sd1", Base: "SD1.5", DisplayName: "Женя", Gender: "woman", Lora: "zhenya_sd1"},
			{Name: "zhenya_z", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Lora: "zhenya_z"},
		}}
		req := snReq("Женя", "", 0, false)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), two, snPipesAll(), q, false, req)
		require.NoError(t, err)
		assert.Equal(t, "Z-Image", q.jobs[0].params.Base)
	})
}

func TestTrainPersonFromSet_RejectsRemovedModes(t *testing.T) {
	a, _ := newTestApp(t)
	for _, mode := range []string{"quick", "continue", "turbo"} {
		_, err := a.TrainPersonFromSet("Кира", "kira", "woman", "Z-Image", mode, false, false)
		require.Error(t, err, mode)
		assert.Contains(t, err.Error(), "удалён")
	}
	for _, mode := range []string{"", "full", "retrain"} {
		_, err := a.TrainPersonFromSet("Кира", "kira", "woman", "Z-Image", mode, false, false)
		require.Error(t, err, mode)
		assert.NotContains(t, err.Error(), "удалён", "mode %q must get past the mode check: %v", mode, err)
	}
}

func featureServer(t *testing.T, features ...string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"name": serverclient.ServerName, "version": "test", "status": "running", "features": features})
	}))
}

func TestPersonWithoutLoraStatus(t *testing.T) {
	t.Run("no server", func(t *testing.T) {
		a, _ := newTestApp(t)
		assert.Equal(t, "no_server", a.PersonWithoutLoraStatus())
	})
	t.Run("new server", func(t *testing.T) {
		a, _ := newTestApp(t)
		ts := featureServer(t, "sdcpp", "lora_train", "person_without_lora")
		t.Cleanup(ts.Close)
		a.serverClient.SetBaseURL(ts.URL)
		assert.Equal(t, "ok", a.PersonWithoutLoraStatus())
	})
	t.Run("old server", func(t *testing.T) {
		a, _ := newTestApp(t)
		ts := featureServer(t, "sdcpp", "lora_train")
		t.Cleanup(ts.Close)
		a.serverClient.SetBaseURL(ts.URL)
		assert.Equal(t, "not_installed", a.PersonWithoutLoraStatus())
	})
}

func TestCreatePerson_Binding(t *testing.T) {
	a, _ := newTestApp(t)
	var got map[string]any
	ts := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": serverclient.ServerName, "version": "test", "status": "running", "features": []string{"person_without_lora"}})
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/api/train/people" {
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
			return
		}
		require.NoError(t, json.NewDecoder(r.Body).Decode(&got))
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"person": map[string]any{"name": got["name"], "trigger": got["name"].(string) + "_woman", "gender": got["gender"], "base": got["base"], "lora": "", "identity": false, "previous": false}})
	}))
	t.Cleanup(ts.Close)
	a.serverClient.SetBaseURL(ts.URL)

	p, err := a.CreatePerson("  Anna ", "woman", "", " Аня ")
	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, "anna", p.Name)
	assert.Equal(t, "", p.Lora)
	assert.Equal(t, map[string]any{"name": "anna", "gender": "woman", "base": "", "display_name": "Аня"}, got)

	t.Run("not configured", func(t *testing.T) {
		b, _ := newTestApp(t)
		_, err := b.CreatePerson("anna", "woman", "", "")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "не настроен")
	})
	t.Run("server error passes through", func(t *testing.T) {
		c, _ := newTestApp(t)
		errTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				_ = json.NewEncoder(w).Encode(map[string]any{"name": serverclient.ServerName, "version": "test", "status": "running", "features": []string{"person_without_lora"}})
				return
			}
			w.WriteHeader(http.StatusConflict)
			_, _ = w.Write([]byte(`{"error":{"code":"display_taken","message":"display name is already used"}}`))
		}))
		t.Cleanup(errTS.Close)
		c.serverClient.SetBaseURL(errTS.URL)
		p, err := c.CreatePerson("maria", "woman", "Z-Image", "Аня")
		var apiErr *serverclient.TrainAPIError
		require.ErrorAs(t, err, &apiErr)
		assert.Equal(t, "display_taken", apiErr.Code)
		assert.Nil(t, p)
	})
}

func TestStylistShoot_AnyStyleOnAnyModelWithoutLora(t *testing.T) {
	withLora := snMarina(true, true)
	faceOnly := spPeople{list: []serverclient.Person{{Name: "face_only", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Identity: true}}}

	for _, tc := range []struct {
		name       string
		base, file string
	}{
		{"Qwen-Image", "Qwen-Image", "qwen_image_2.1-Q8_0.gguf"},
		{"Chroma", "Chroma", "Chroma1-HD.gguf"},
		{"Flux.3", "Flux.3", "flux3-image-klein-Q8_0.gguf"},
		{"SD 1.5", "SD 1.5", "dreamshaper_8.safetensors"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db, err := preset.Open(":memory:")
			require.NoError(t, err)
			t.Cleanup(func() { db.Close() })
			pr := &preset.Preset{Name: "Look " + tc.name, PresetType: "realism", Prompt: "photo", ModelName: tc.file, Sampler: "euler", Steps: 20, CfgScale: 6}
			require.NoError(t, db.Create(pr))
			pipes := snBoth{snPresets{db: db}}

			for _, who := range []struct {
				label  string
				people spPeople
				req    StylistShootRequest
			}{
				{"person with a face only", faceOnly, snReq("Женя", "", 0, true)},
				{"person with a LoRA, LoRA off", withLora, snReq("Марина", "", 0, true)},
			} {
				t.Run(who.label, func(t *testing.T) {
					req := who.req
					req.NoLora, req.Preset = true, pr.ID
					q := &spQueue{}
					_, err := stylistShoot(context.Background(), who.people, pipes, q, false, req)
					require.NoError(t, err)
					require.Len(t, q.jobs, 1)
					p := q.jobs[0].params
					assert.Equal(t, pr.ID, p.Preset)
					assert.Equal(t, tc.base, p.Base)
					assert.Equal(t, tc.file, p.Model)
					assert.True(t, p.FaceSwap)
					assert.Empty(t, p.PersonLora)
					assert.False(t, p.FacePass)
					assert.Equal(t, stylist.Height, p.Height, "frame size comes from the plan, not from the shoot table")
				})
			}

			t.Run("the LoRA on: still refused, there is no LoRA for this model", func(t *testing.T) {
				req := snReq("Марина", "", 0, true)
				req.Preset = pr.ID
				q := &spQueue{}
				_, err := stylistShoot(context.Background(), withLora, pipes, q, false, req)
				require.Error(t, err)
				assert.Empty(t, q.jobs)
			})
		})
	}

	t.Run("a bare model outside the shoot table is still refused: nothing to take the settings from", func(t *testing.T) {
		req := snReq("Женя", "Chroma", 0, true)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), faceOnly, snPipesAll(), q, false, req)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "стил")
		assert.Empty(t, q.jobs)
	})
}

func TestStylistShoot_QwenImageInTheShootTable(t *testing.T) {
	qwenLora := spPeople{list: []serverclient.Person{snPerson("vera_test_qwen", "Qwen-Image", "Вера", false)}}

	t.Run("a bare base frame goes through the shoot table", func(t *testing.T) {
		req := snReq("Вера", "Qwen-Image", 0, false)
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), qwenLora, snPipesAll(), q, false, req)
		require.NoError(t, err, "the Qwen-Image LoRA target must be accepted")
		require.Len(t, q.jobs, 1)
		p := q.jobs[0].params
		assert.Equal(t, "Qwen-Image", p.Base)
		assert.Equal(t, stylist.Models["Qwen-Image"].Model, p.Model)
		assert.Contains(t, p.Prompt, "<lora:vera_test_qwen:1>")
		assert.Empty(t, p.PersonLora)
	})

	t.Run("the LoRA off still shoots the Qwen base", func(t *testing.T) {
		req := snReq("Вера", "Qwen-Image", 0, false)
		req.NoLora = true
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), qwenLora, snPipesAll(), q, false, req)
		require.NoError(t, err)
		require.Len(t, q.jobs, 1)
		p := q.jobs[0].params
		assert.Equal(t, "Qwen-Image", p.Base)
		assert.NotContains(t, p.Prompt, "<lora:")
		assert.Empty(t, p.PersonLora)
	})
}

func TestStylistShoot_StyleOnAModelOutsideTheCatalog(t *testing.T) {
	db, err := preset.Open(":memory:")
	require.NoError(t, err)
	t.Cleanup(func() { db.Close() })
	const model = "some-model-nobody-knows-Q4_K_M.gguf"
	if generation.ModelBase(model) != "" {
		t.Skip("the invented model turned out to be in the catalog")
	}
	proseStyle := &preset.Preset{Name: "Window light", PresetType: "custom", Prompt: "A close-up portrait of a woman sitting by a window in soft daylight. She wears a loose linen shirt and looks slightly past the camera.", ModelName: model, Sampler: "euler", Steps: 35, CfgScale: 5}
	tagStyle := &preset.Preset{Name: "Tag look", PresetType: "custom", Prompt: "close-up, 1woman, soft daylight, loose linen shirt, looking at viewer, depth of field", ModelName: model, Sampler: "euler", Steps: 28, CfgScale: 7}
	require.NoError(t, db.Create(proseStyle))
	require.NoError(t, db.Create(tagStyle))
	pipes := snBoth{snPresets{db: db}}
	faceOnly := spPeople{list: []serverclient.Person{{Name: "face_only", Base: "Z-Image", DisplayName: "Женя", Gender: "woman", Identity: true}}}

	for _, tc := range []struct {
		name    string
		id      int64
		prose   bool
		sampler string
		steps   int
	}{
		{"a style written in prose", proseStyle.ID, true, "euler", 35},
		{"a style written as tags", tagStyle.ID, false, "euler", 28},
	} {
		t.Run(tc.name, func(t *testing.T) {
			req := snReq("Женя", "", 0, true)
			req.NoLora, req.Preset = true, tc.id
			req.Series[0].Shots[0].Framing = "close"
			q := &spQueue{}
			_, err := stylistShoot(context.Background(), faceOnly, pipes, q, false, req)
			require.NoError(t, err)
			require.Len(t, q.jobs, 1)
			p := q.jobs[0].params
			assert.Equal(t, tc.id, p.Preset)
			assert.Equal(t, model, p.Model)
			assert.NotEmpty(t, p.Base, "the base is recorded so the queue runner accepts the frame")
			assert.True(t, p.FaceSwap)
			assert.Equal(t, "face_only", p.FaceSwapName)
			assert.Empty(t, p.PersonLora)
			assert.False(t, p.FacePass)
			assert.Equal(t, stylist.Height, p.Height)
			if tc.prose {
				assert.Contains(t, p.Prompt, ". Wearing ", "the frame follows the style: prose")
				assert.NotContains(t, p.Prompt, ", BREAK, ")
			} else {
				assert.True(t, strings.HasPrefix(p.Prompt, "close-up, head and shoulders"), p.Prompt)
				assert.NotContains(t, p.Prompt, ". ", "the frame follows the style: tags")
			}
		})
	}

	t.Run("the LoRA on: still refused, there is no LoRA for this model", func(t *testing.T) {
		req := snReq("Женя", "", 0, true)
		req.Preset = proseStyle.ID
		q := &spQueue{}
		_, err := stylistShoot(context.Background(), faceOnly, pipes, q, false, req)
		require.Error(t, err)
		assert.Empty(t, q.jobs)
	})
}

func TestStylistPlanning_LoRAOffReachesThePlanner(t *testing.T) {
	off := false
	req := stylist.SuggestRequest{Plan: stylist.PlanRequest{Person: "Марина", Gender: "woman", Frames: 1}}
	assert.False(t, req.LoraOff(), "by default the LoRA is on")
	req.UseLora = &off
	assert.True(t, req.LoraOff(), "the checkbox off reaches the planner")

	raw, err := json.Marshal(map[string]any{"plan": map[string]any{"person": "Марина"}, "use_lora": false})
	require.NoError(t, err)
	var decoded stylist.SuggestRequest
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.True(t, decoded.LoraOff(), "the flag survives the wire format the page sends")

	raw, err = json.Marshal(map[string]any{"plan": map[string]any{"person": "Марина"}})
	require.NoError(t, err)
	decoded = stylist.SuggestRequest{}
	require.NoError(t, json.Unmarshal(raw, &decoded))
	assert.False(t, decoded.LoraOff(), "an old page without the field keeps the LoRA on")
}
