package mcp

import (
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/sd"
	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/Zazza/imagecaster/internal/stylist"
)

func nlWoman() []serverclient.Person {
	return []serverclient.Person{
		pnPerson("test_woman", "Z-Image", "Женя", true),
		pnPerson("test_woman_sdxl", "SDXL", "Женя", false),
	}
}

func nlNoFace() []serverclient.Person {
	return []serverclient.Person{pnPerson("test_woman", "Z-Image", "Женя", false)}
}

func nlPreset(t *testing.T, db *preset.DB, name, model, prompt string) *preset.Preset {
	t.Helper()
	p := &preset.Preset{Name: name, PresetType: "realism", Prompt: prompt, ModelName: model, Sampler: "euler", Steps: 8, CfgScale: 1}
	require.NoError(t, db.Create(p))
	return p
}

func TestStylistShoot_NoLoRAOnAnotherBaseCarriesTheTargetBase(t *testing.T) {
	t.Parallel()
	moss := stylist.Models["Moss-Image"]
	extra := map[string]any{"person_lora": false, "face_swap": true, "base": "Moss-Image"}

	t.Run("queued frame", func(t *testing.T) {
		env := pnNewEnv(t, nlWoman(), true)

		m, out := styCall(t, env.s, "stylist_shoot", pnArgs("Женя", extra))

		ids := pnJobIDs(t, out)
		require.Len(t, ids, 1)
		_, p := sqJob(t, env.store, ids[0])
		assert.Equal(t, "Moss-Image", p.Base, "the frame must carry the base the plan shoots on, not the base of the person's card")
		assert.Equal(t, moss.Model, p.Model)
		assert.Equal(t, "Moss-Image", m["base"])
		assert.Equal(t, "", m["lora"], "no LoRA of the person is applied")

		shooter := &fakeShooter{}
		_, err := RunShootFrame(shooter, &fakeSessions{}, &stubFaceEng{}, nil, p)
		require.NoError(t, err)
		calls := shooter.genCalls()
		require.Len(t, calls, 1)
		assert.Equal(t, moss.Sampler, calls[0].Sampler)
		assert.Equal(t, moss.Steps, calls[0].Steps)
		assert.InDelta(t, moss.CFG, calls[0].CfgScale, 1e-9)
		assert.Equal(t, []string{moss.Model}, calls[0].SelectedModels)
	})

	t.Run("frame without the queue", func(t *testing.T) {
		env := pnNewEnv(t, nlWoman(), false)

		m, out := styCall(t, env.s, "stylist_shoot", pnArgs("Женя", extra))

		assert.Equal(t, "Moss-Image", m["base"], out)
		assert.Equal(t, moss.Model, m["model"])
	})

	t.Run("pipeline answers without the LoRA", func(t *testing.T) {
		env := pnNewEnv(t, nlWoman(), true)
		id := env.pipeline(t, "Цепочка", "Z-Image", "SDXL")

		m, _ := styCall(t, env.s, "stylist_shoot", pnArgs("Женя", map[string]any{
			"person_lora": false, "face_swap": true, "pipeline": float64(id),
		}))

		assert.Equal(t, "Z-Image", m["base"])
		assert.Equal(t, "", m["lora"], "the answer must not name a LoRA that is not applied")
		assert.Nil(t, m["loras"])
		assert.Equal(t, "Цепочка", m["pipeline"])
	})

	t.Run("one LoRA card: the base is not required", func(t *testing.T) {
		env := pnNewEnv(t, []serverclient.Person{pnPerson("test_woman", "Z-Image", "Женя", true)}, true)

		m, _ := styCall(t, env.s, "stylist_shoot", pnArgs("Женя", map[string]any{
			"person_lora": false, "face_swap": true,
		}))

		assert.Equal(t, "Z-Image", m["base"], "the only card of the person decides the base, as it does with the LoRA on")
		assert.Equal(t, "", m["lora"])
	})
}

func TestTools_GeneratePersonByLoraNameOnAModelOutsideTheCatalog(t *testing.T) {
	t.Parallel()
	const model = "some-model-nobody-knows-Q4_K_M.gguf"
	if generation.ModelBase(model) != "" {
		t.Skip("the invented model turned out to be in the catalog")
	}
	for _, tc := range []struct {
		name     string
		people   []serverclient.Person
		person   map[string]any
		wantFace []string
	}{
		{name: "face swap by the LoRA name", people: nlWoman(), person: map[string]any{"name": "test_woman", "face_swap": true}, wantFace: []string{"test_woman"}},
		{name: "no face swap: nothing to apply", people: nlWoman(), person: map[string]any{"name": "test_woman"}},
		{name: "the person has no face", people: nlNoFace(), person: map[string]any{"name": "test_woman", "face_swap": true}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			e := pprNewEnv(t, tc.people)
			p := nlPreset(t, e.db, "Custom look", model, "photo")
			call := func(person map[string]any) (string, error) {
				return styExec(e.srv, "generate", map[string]any{
					"preset_id": float64(p.ID), "seed": float64(3), "overrides": map[string]any{"person": person},
				})
			}
			byName := map[string]any{}
			for k, v := range tc.person {
				byName[k] = v
			}
			byName["name"] = "Женя"

			out, err := call(tc.person)

			if tc.wantFace == nil {
				_, errByName := call(byName)
				require.Error(t, errByName)
				require.Error(t, err, out)
				assert.Equal(t, errByName.Error(), err.Error(), "the LoRA name must not change the answer the display name gets")
				assert.Zero(t, e.sd.calls())
				return
			}
			require.NoError(t, err, out)
			reqs := e.sd.txtReqs()
			require.Len(t, reqs, 1)
			assert.Empty(t, pprLoras(reqs[0].Prompt), "a LoRA of another base must not reach a model the catalog does not know: %s", reqs[0].Prompt)
			assert.Equal(t, tc.wantFace, e.sd.persons)
		})
	}
}

func TestResolvePerson_LoRAOffOnAModelWithoutLoRA(t *testing.T) {
	t.Parallel()
	moss := pnModels("Moss-Image")

	t.Run("the face swap and a face: applied without the LoRA", func(t *testing.T) {
		ov, err := resolvePerson(nlWoman(), "Женя", moss, true, false)
		require.NoError(t, err)
		assert.Equal(t, "test_woman", ov.FaceSwapName)
		assert.True(t, ov.FaceSwap)
		require.NotNil(t, ov.Lora)
		assert.False(t, *ov.Lora)
		assert.Empty(t, ov.Loras)
	})

	t.Run("no face swap: nothing to apply", func(t *testing.T) {
		_, err := resolvePerson(nlWoman(), "Женя", moss, false, false)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "нечего применять")
		assert.Contains(t, err.Error(), "face_swap")
		assert.NotContains(t, err.Error(), "нет LoRA для моделей этой генерации", "the caller switched the LoRA off: the LoRA is not what is missing")
	})

	t.Run("the face swap is asked but there is no face", func(t *testing.T) {
		_, err := resolvePerson(nlNoFace(), "Женя", moss, true, false)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "нечего применять")
		assert.Contains(t, err.Error(), "нет лица для подмены", "the same advice to switch the face swap on would lead in a circle")
		assert.NotContains(t, err.Error(), "включите face_swap, чтобы")
	})

	t.Run("the LoRA on: the message about the LoRA stays", func(t *testing.T) {
		_, err := resolvePerson(nlWoman(), "Женя", moss, false, true)
		require.Error(t, err)
		assert.Contains(t, err.Error(), "нет LoRA для моделей этой генерации")
		assert.Contains(t, err.Error(), "Z-Image")
	})
}

func TestTools_CompoundGenerate_LoRAOffOnStepsWithoutLoRA(t *testing.T) {
	t.Parallel()
	run := func(t *testing.T, extra map[string]any) (*pprEnv, string, error) {
		e := pprNewEnv(t, []serverclient.Person{pnPerson("test_woman", "Z-Image", "Женя", true)})
		x := e.preset(t, "x", "SDXL", `[{"name":"film","weight":0.55}]`)
		cp := &preset.CompoundPreset{Name: "Только SDXL", Steps: []preset.CompoundPresetStep{{StepOrder: 1, PresetID: x.ID}}}
		require.NoError(t, e.db.CreateCompoundPreset(cp))
		args := map[string]any{"compound_preset_id": float64(cp.ID), "description": "a woman on a pier", "seed": float64(2), "person": "Женя", "person_lora": false}
		for k, v := range extra {
			args[k] = v
		}
		out, err := styExec(e.srv, "compound_generate", args)
		return e, out, err
	}

	t.Run("no face swap: nothing to apply", func(t *testing.T) {
		e, out, err := run(t, nil)
		require.Error(t, err, out)
		assert.Contains(t, err.Error(), "нечего применять")
		assert.NotContains(t, err.Error(), "нет LoRA для моделей этой генерации")
		assert.Zero(t, e.sd.calls())
	})

	t.Run("the face swap: applied without the LoRA", func(t *testing.T) {
		e, out, err := run(t, map[string]any{"face_swap": true})
		require.NoError(t, err, out)
		prompts := e.sd.prompts()
		require.Len(t, prompts, 1)
		assert.Equal(t, map[string]string{"film": "0.55"}, pprLoras(prompts[0]), prompts[0])
		assert.Equal(t, []string{"test_woman"}, e.sd.persons)
	})
}

const nlLockedTargetError = "закреплённая модель или пресет недоступны"

func TestStylistAutoTools_PersonLoRAParameter(t *testing.T) {
	t.Parallel()
	moss := stylist.Models["Moss-Image"].Model
	newEnv := func(t *testing.T) (*tlEnv, string) {
		env := newLocalTLEnv(t)
		env.srv.deps.People = &fakePeople{people: nlWoman()}
		env.sd.models = []sd.SDModel{{Name: moss}, {Name: stylist.Models["SDXL"].Model}}
		p := nlPreset(t, env.db, "Moss look", moss, "photo")
		return env, "preset:" + fmt.Sprint(p.ID)
	}

	t.Run("stylist_shoot_options", func(t *testing.T) {
		env, target := newEnv(t)
		optionIDs := func(args map[string]any) []string {
			out, err := styExec(env.srv, "stylist_shoot_options", args)
			require.NoError(t, err, out)
			var options []map[string]any
			require.NoError(t, json.Unmarshal([]byte(out), &options), out)
			var ids []string
			for _, o := range options {
				ids = append(ids, o["id"].(string))
			}
			return ids
		}
		assert.NotContains(t, optionIDs(map[string]any{"person": "Женя"}), target, "the LoRA on: the bases of the person's LoRA")
		assert.NotContains(t, optionIDs(map[string]any{"person": "Женя", "person_lora": true}), target, "true is the same as the default")
		assert.Contains(t, optionIDs(map[string]any{"person": "Женя", "person_lora": false}), target, "the LoRA off: a style on a model without the person's LoRA")
	})

	t.Run("stylist_suggest", func(t *testing.T) {
		for _, tc := range []struct {
			name   string
			args   map[string]any
			locked bool
		}{
			{name: "the LoRA on: the locked style is unavailable", args: nil, locked: true},
			{name: "the LoRA off: the locked style is accepted", args: map[string]any{"person_lora": false}, locked: false},
		} {
			t.Run(tc.name, func(t *testing.T) {
				env, target := newEnv(t)
				args := map[string]any{"plan": map[string]any{"person": "Женя", "frames": 2, "wish": "noir"}, "target": target}
				for k, v := range tc.args {
					args[k] = v
				}

				out, err := styExec(env.srv, "stylist_suggest", args)

				require.Error(t, err, "the fake LLM answer never becomes a plan: %s", out)
				if tc.locked {
					assert.Contains(t, err.Error(), nlLockedTargetError)
				} else {
					assert.NotContains(t, err.Error(), nlLockedTargetError)
				}
				assert.Empty(t, env.sd.txt)
			})
		}
	})

	t.Run("the field is described in both schemas", func(t *testing.T) {
		s := NewServer(Deps{})
		RegisterTools(s)
		for _, name := range []string{"stylist_shoot_options", "stylist_suggest"} {
			schema := s.tools[name].InputSchema
			field, ok := schema["properties"].(map[string]any)["person_lora"].(map[string]any)
			require.True(t, ok, "%s must describe person_lora", name)
			assert.Equal(t, "boolean", field["type"], name)
			required, _ := schema["required"].([]string)
			assert.NotContains(t, required, "person_lora", name)
		}
	})
}
