package generation

import (
	"errors"
	"strings"
	"sync"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/sd"
)

const mossTestModel = "moss_image_sft_bf16"
const mossTestVision = "mmproj-qwen35-9b-F16.gguf"

func TestResolveEditModel_Moss(t *testing.T) {
	t.Parallel()
	for _, in := range []string{"moss", mossTestModel, mossTestModel + ".safetensors", "MOSS-Image-SFT-Q4_K.gguf"} {
		t.Run(in, func(t *testing.T) {
			t.Parallel()
			p, err := resolveEditModel(in)
			require.NoError(t, err)
			assert.Equal(t, "moss", p.family)
			assert.True(t, config.ModelMatchesCSV(p.model, "moss"), p.model)
			assert.Equal(t, mossEditSteps, p.steps)
			assert.InDelta(t, mossEditCfgScale, p.cfg, 1e-9)
		})
	}
}

func TestWithEditReference_MossSetsMossFlagAndVision(t *testing.T) {
	t.Parallel()
	plain := modelSpec(mossTestModel)
	ref := withEditReference(plain)
	assert.True(t, ref.MossReference)
	assert.False(t, ref.KleinReference)
	assert.Equal(t, plain.Checkpoint, ref.Checkpoint)
	assert.Contains(t, ref.Modules, mossTestVision)
	for _, m := range plain.Modules {
		assert.Contains(t, ref.Modules, m)
	}
	assert.False(t, hasMMProj(plain.Modules), "withEditReference must not mutate the plain spec")
}

func TestWithReference_MossStaysKleinFlagForRemix(t *testing.T) {
	t.Parallel()
	ref := withReference(modelSpec(mossTestModel))
	assert.True(t, ref.KleinReference, "plain withReference keeps the Klein flag for every model")
	assert.False(t, ref.MossReference)
}

func TestWithEditReference_NonMossKeepsKleinFlag(t *testing.T) {
	t.Parallel()
	for _, m := range []string{kleinTestModel, qwenTestModel} {
		ref := withEditReference(modelSpec(m))
		assert.True(t, ref.KleinReference, m)
		assert.False(t, ref.MossReference, m)
	}
}

func TestRefEditWorkSize_MossAligned16(t *testing.T) {
	t.Parallel()
	w, h := refEditWorkSize(mossTestModel, 1024, 1536)
	assert.Zero(t, w%editAlign)
	assert.Zero(t, h%editAlign)
	assertKleinWorkSize(t, 1024, 1536, w, h)
}

func TestAppendMossEditLora(t *testing.T) {
	t.Parallel()
	got, err := appendMossEditLora(nil)
	require.NoError(t, err)
	require.Len(t, got, 1)
	assert.Equal(t, mossEditLoraName, got[0].Name)
	assert.InDelta(t, mossEditLoraWeight, got[0].Weight, 1e-9)

	user := []preset.LoRAEntry{{Name: "ultra_real_moss_v3", Weight: 0.8}}
	got, err = appendMossEditLora(user)
	require.NoError(t, err)
	require.Len(t, got, 2)
	assert.Equal(t, "ultra_real_moss_v3", got[0].Name)
	assert.Equal(t, mossEditLoraName, got[1].Name)

	got, err = appendMossEditLora([]preset.LoRAEntry{{Name: "ArmV5-Moss-Edit-Lora", Weight: 0.7}})
	require.NoError(t, err)
	require.Len(t, got, 1, "already present: no duplicate, user weight kept")
	assert.InDelta(t, 0.7, got[0].Weight, 1e-9)

	maxOwn := make([]preset.LoRAEntry, editMaxLoras-1)
	for i := range maxOwn {
		maxOwn[i] = preset.LoRAEntry{Name: "x" + string(rune('a'+i)), Weight: 1}
	}
	got, err = appendMossEditLora(maxOwn)
	require.NoError(t, err)
	assert.Len(t, got, editMaxLoras, "edit LoRA takes the last slot")

	full := append(append([]preset.LoRAEntry{}, maxOwn...), preset.LoRAEntry{Name: "overflow", Weight: 1})
	_, err = appendMossEditLora(full)
	require.Error(t, err, "a full list must fail instead of silently dropping the edit LoRA")
	assert.Contains(t, err.Error(), "edit LoRA")

	assert.Equal(t, maxOwn, removeMossEditLora(got), "only the user's loras remain for redenoise")
	assert.Empty(t, removeMossEditLora([]preset.LoRAEntry{{Name: "ARMV5-MOSS-EDIT-LORA", Weight: 1}}))
}

func TestEditSchedulerFor(t *testing.T) {
	t.Parallel()
	assert.Equal(t, mossEditScheduler, editSchedulerFor("moss"))
	for _, f := range []string{"klein", "flux3", "qwen-image,qwen_image", ""} {
		assert.Equal(t, editScheduler, editSchedulerFor(f), f)
	}
}

type mossEditRec struct {
	mu      sync.Mutex
	reqs    []sd.Img2ImgRequest
	loraOK  bool
	loraErr error
}

func (r *mossEditRec) mock(t *testing.T) *mockSD {
	return &mockSD{
		img2img: func(req sd.Img2ImgRequest) (*sd.Txt2ImgResponse, error) {
			r.mu.Lock()
			defer r.mu.Unlock()
			r.reqs = append(r.reqs, req)
			return &sd.Txt2ImgResponse{Images: []string{solidPNGBase64(t, req.Width, req.Height, workGray)}}, nil
		},
		upscale: func(in, upscaler string, scale float64) (string, error) {
			return in, nil
		},
		getLoRAs: func() ([]sd.LoRA, error) {
			if r.loraErr != nil {
				return nil, r.loraErr
			}
			if !r.loraOK {
				return []sd.LoRA{{Name: "Moss_DMD_8step", Path: "Moss_DMD_8step.safetensors"}, {Name: "Moss_Edit_LoRA", Path: "Moss_Edit_LoRA.safetensors"}}, nil
			}
			return []sd.LoRA{{Name: mossEditLoraName, Path: mossEditLoraName + ".safetensors"}}, nil
		},
	}
}

func TestEditImage_MossNeedsEditLoraOnServer(t *testing.T) {
	t.Parallel()
	for _, tc := range []struct {
		name string
		set  func(r *mossEditRec)
		want string
	}{
		{"lora missing", func(r *mossEditRec) { r.loraOK = false }, "not on the server"},
		{"inventory error", func(r *mossEditRec) { r.loraErr = errors.New("loras offline") }, "loras offline"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			db := openTestDB(t)
			rec := &mossEditRec{loraOK: true}
			tc.set(rec)
			svc := newTestService(t, db, &mockLLM{}, rec.mock(t))
			svc.ctx = t.Context()
			svc.sessions = &mockSessions{}
			_, err := svc.EditImage(EditImageParams{Model: "moss", ImageBase64: makePNGBase64(t, 512, 768), Instruction: "add a red scarf"})
			require.Error(t, err)
			assert.Contains(t, err.Error(), tc.want)
			assert.Empty(t, rec.reqs, "no SD generation without the edit LoRA")
		})
	}
}

func TestEditImage_MossTooManyOwnLoras(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	rec := &mossEditRec{loraOK: true}
	svc := newTestService(t, db, &mockLLM{}, rec.mock(t))
	svc.ctx = t.Context()
	svc.sessions = &mockSessions{}
	own := make([]preset.LoRAEntry, editMaxLoras)
	for i := range own {
		own[i] = preset.LoRAEntry{Name: "l" + string(rune('a'+i)), Weight: 1}
	}
	_, err := svc.EditImage(EditImageParams{Model: "moss", ImageBase64: makePNGBase64(t, 512, 768), Instruction: "add a red scarf", Loras: own})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "edit LoRA")
	assert.Empty(t, rec.reqs)
}

func TestEditImage_MossRequest(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	rec := &mossEditRec{loraOK: true}
	svc := newTestService(t, db, &mockLLM{}, rec.mock(t))
	svc.ctx = t.Context()
	svc.sessions = &mockSessions{}

	_, err := svc.EditImage(EditImageParams{
		Model:       "moss",
		ImageBase64: makePNGBase64(t, 1024, 1536),
		Instruction: "change the top to a dark blue sweater",
		Seed:        int64Ptr(7),
	})
	require.NoError(t, err)

	rec.mu.Lock()
	defer rec.mu.Unlock()
	require.Len(t, rec.reqs, 1)
	req := rec.reqs[0]
	assert.True(t, req.Model.MossReference)
	assert.False(t, req.Model.KleinReference)
	assert.Equal(t, mossEditModel, req.Model.Checkpoint)
	assert.Contains(t, req.Model.Modules, mossTestVision)
	assert.Contains(t, req.Model.Modules, mossTEModule)
	assert.Contains(t, req.Model.Modules, mossVAEModule)
	assert.Equal(t, mossEditScheduler, req.Scheduler)
	assert.Equal(t, editSampler, req.SamplerName)
	assert.Equal(t, mossEditSteps, req.Steps)
	assert.InDelta(t, mossEditCfgScale, req.CfgScale, 1e-9)
	require.NotNil(t, req.DenoisingStrength)
	assert.InDelta(t, editDenoise, *req.DenoisingStrength, 1e-9)
	assert.Zero(t, req.Width%editAlign)
	assert.Zero(t, req.Height%editAlign)
	assert.Contains(t, req.Prompt, "<lora:"+mossEditLoraName+":1>")
	assert.Less(t, strings.Index(req.Prompt, "<lora:"), strings.Index(req.Prompt, "Change only"), "lora tag goes before the instruction: %q", req.Prompt)
	assert.Contains(t, req.Prompt, "Change only change the top to a dark blue sweater")
	assert.True(t, strings.HasSuffix(req.Prompt, editPromptSuffix))
}

func TestEditImage_MossUserLoraKept(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	rec := &mossEditRec{loraOK: true}
	svc := newTestService(t, db, &mockLLM{}, rec.mock(t))
	svc.ctx = t.Context()
	svc.sessions = &mockSessions{}

	_, err := svc.EditImage(EditImageParams{
		Model:       "moss",
		ImageBase64: makePNGBase64(t, 600, 800),
		Instruction: "add a red scarf",
		Loras:       []preset.LoRAEntry{{Name: "ultra_real_moss_v3", Weight: 0.8}},
	})
	require.NoError(t, err)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	require.Len(t, rec.reqs, 1)
	assert.Contains(t, rec.reqs[0].Prompt, "<lora:ultra_real_moss_v3:0.8>")
	assert.Contains(t, rec.reqs[0].Prompt, "<lora:"+mossEditLoraName+":1>")
}

func TestEditImage_MossQualityRedenoiseWithoutEditLora(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	res := &preset.Resolution{Name: "moss-q-2048", Width: 2048, Height: 3072}
	require.NoError(t, db.CreateResolution(res))
	rec := &mossEditRec{loraOK: true}
	mock := rec.mock(t)
	mock.getUpscalers = func() ([]sd.Upscaler, error) {
		return []sd.Upscaler{{Name: "RealESRGAN_x4plus"}}, nil
	}
	svc := newTestService(t, db, &mockLLM{}, mock)
	svc.ctx = t.Context()
	svc.sessions = &mockSessions{}

	rid := res.ID
	_, err := svc.EditImage(EditImageParams{
		Model:        "moss",
		ImageBase64:  makePNGBase64(t, 1024, 1536),
		Instruction:  "make it evening light",
		OutputMode:   "quality",
		ResolutionID: &rid,
	})
	require.NoError(t, err)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	require.Len(t, rec.reqs, 2, "edit pass + redenoise pass")
	assert.Contains(t, rec.reqs[0].Prompt, "<lora:"+mossEditLoraName+":1>")
	rd := rec.reqs[1]
	assert.False(t, rd.Model.MossReference, "redenoise runs in plain Moss mode")
	assert.False(t, rd.Model.KleinReference)
	assert.NotContains(t, rd.Prompt, "<lora:"+mossEditLoraName, "edit LoRA must not leak into redenoise")
	assert.Contains(t, rd.Prompt, "make it evening light", "instruction kept for redenoise")
	assert.Equal(t, editScheduler, rd.Scheduler)
	require.NotNil(t, rd.DenoisingStrength)
	assert.InDelta(t, qualityRedenoise, *rd.DenoisingStrength, 1e-9)
}

func TestIsPostReferenceModel_MossNotIncluded(t *testing.T) {
	t.Parallel()
	assert.False(t, isPostReferenceModel(mossTestModel), "Remix preserve-identity stays on Klein/Qwen/Flux.3")
}

func TestResolvePostEditor_MossGetsEditLora(t *testing.T) {
	t.Parallel()
	prof, err := resolvePostEditor(&PostEditorParams{Model: "moss", Loras: []preset.LoRAEntry{{Name: "ultra_real_moss_v3", Weight: 0.8}}}, objectSteps)
	require.NoError(t, err)
	assert.True(t, prof.moss())
	assert.Equal(t, mossEditSteps, prof.steps, "Moss profile overrides the legacy Klein step count")
	assert.InDelta(t, mossEditCfgScale, prof.cfg, 1e-9)
	require.Len(t, prof.loras, 2)
	assert.Equal(t, "ultra_real_moss_v3", prof.loras[0].Name)
	assert.Equal(t, mossEditLoraName, prof.loras[1].Name)
	assert.Contains(t, prof.prompt("fix the hands"), "<lora:ultra_real_moss_v3:0.8> <lora:"+mossEditLoraName+":1>")

	own := make([]preset.LoRAEntry, editMaxLoras)
	for i := range own {
		own[i] = preset.LoRAEntry{Name: "l" + string(rune('a'+i)), Weight: 1}
	}
	_, err = resolvePostEditor(&PostEditorParams{Model: "moss", Loras: own}, objectSteps)
	require.Error(t, err, "no silent slot drop")

	klein, err := resolvePostEditor(&PostEditorParams{Model: "klein"}, objectSteps)
	require.NoError(t, err)
	assert.False(t, klein.moss())
	assert.Empty(t, klein.loras, "non-Moss profiles get no edit LoRA")
	assert.Equal(t, editScheduler, klein.scheduler())
}

func TestPostEditorProfile_ReferenceSpec(t *testing.T) {
	t.Parallel()
	moss, err := resolvePostEditor(&PostEditorParams{Model: "moss"}, objectSteps)
	require.NoError(t, err)
	spec := moss.referenceSpec()
	assert.True(t, spec.MossReference)
	assert.False(t, spec.KleinReference)
	assert.Contains(t, spec.Modules, mossTestVision)
	assert.Equal(t, mossEditScheduler, moss.scheduler())

	klein, err := resolvePostEditor(&PostEditorParams{Model: "klein"}, objectSteps)
	require.NoError(t, err)
	assert.True(t, klein.referenceSpec().KleinReference)
	assert.False(t, klein.referenceSpec().MossReference)
	assert.Equal(t, editScheduler, klein.scheduler())
}
