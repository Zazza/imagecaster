package generation

import (
	"image"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/sd"
)

func mossLoraOnServer(t *testing.T, svc *Service, present bool) {
	t.Helper()
	m, ok := svc.sd.(*mockSD)
	require.True(t, ok, "test service must hold a *mockSD")
	m.mu.Lock()
	defer m.mu.Unlock()
	m.getLoRAs = func() ([]sd.LoRA, error) {
		if !present {
			return []sd.LoRA{{Name: "Moss_Edit_LoRA", Path: "Moss_Edit_LoRA.safetensors"}}, nil
		}
		return []sd.LoRA{{Name: mossEditLoraName, Path: mossEditLoraName + ".safetensors"}}, nil
	}
}

func assertMossReferenceRequest(t *testing.T, req sd.Img2ImgRequest) {
	t.Helper()
	assert.True(t, req.Model.MossReference, "moss_reference flag")
	assert.False(t, req.Model.KleinReference, "no Klein flag")
	assert.Equal(t, mossEditModel, req.Model.Checkpoint)
	assert.Contains(t, req.Model.Modules, mossTestVision)
	assert.Equal(t, mossEditScheduler, req.Scheduler)
	assert.Equal(t, mossEditSteps, req.Steps)
	assert.InDelta(t, mossEditCfgScale, req.CfgScale, 1e-9)
	assert.Contains(t, req.Prompt, "<lora:"+mossEditLoraName+":1>")
	assert.LessOrEqual(t, req.Width*req.Height, 1024*1536, "work size stays at the 1 MP Klein-sized box")
}

func TestEffect_MossEditor(t *testing.T) {
	t.Parallel()
	svc, rec, presetID := emoSetup(t)
	mossLoraOnServer(t, svc, true)
	params := emoParams(t, presetID, "", "")
	params.Editor = &PostEditorParams{Model: "moss"}

	_, err := svc.GenerateFromImage(params)
	require.NoError(t, err)
	reqs := rec.requests()
	require.Len(t, reqs, 1)
	assertMossReferenceRequest(t, reqs[0])
	assert.Contains(t, reqs[0].Prompt, emoPresetPrompt, "effect prompt is kept")
}

func TestEffect_MossEditorNeedsLora(t *testing.T) {
	t.Parallel()
	svc, rec, presetID := emoSetup(t)
	mossLoraOnServer(t, svc, false)
	params := emoParams(t, presetID, "", "")
	params.Editor = &PostEditorParams{Model: "moss"}

	_, err := svc.GenerateFromImage(params)
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not on the server")
	assert.Empty(t, rec.requests(), "no generation without the edit LoRA")
}

func TestRemix_PreserveIdentityStillRejectsMoss(t *testing.T) {
	t.Parallel()
	svc, rec, presetID := emoSetup(t)
	params := emoParams(t, presetID, mossTestModel, "")
	params.Editor = nil

	_, err := svc.GenerateFromImage(params)
	require.Error(t, err, "Remix keep-face has no instruction, so Moss stays out of it")
	assert.Contains(t, err.Error(), "preserve identity requires")
	assert.Empty(t, rec.requests())
}

func TestApplyLook_MossEditor(t *testing.T) {
	t.Parallel()
	svc, rec, _ := emoSetup(t)
	mossLoraOnServer(t, svc, true)

	_, err := svc.ApplyPostLook(ApplyLookParams{
		ImageBase64: makePNGBase64(t, 1024, 1536),
		Text:        "cold blue evening light with film grain",
		Strength:    freeLookFull,
		Editor:      &PostEditorParams{Model: "moss", Loras: []preset.LoRAEntry{{Name: "SharedDetail", Weight: 0.5}}},
	})
	require.NoError(t, err)
	reqs := rec.requests()
	require.Len(t, reqs, 1)
	assertMossReferenceRequest(t, reqs[0])
	assert.Contains(t, reqs[0].Prompt, "<lora:SharedDetail:0.5>")
}

func TestApplyLook_MossEditorNeedsLora(t *testing.T) {
	t.Parallel()
	svc, rec, _ := emoSetup(t)
	mossLoraOnServer(t, svc, false)

	_, err := svc.ApplyPostLook(ApplyLookParams{
		ImageBase64: makePNGBase64(t, objTestSize, objTestSize),
		Text:        freeLookRequested,
		Strength:    freeLookPartial,
		Editor:      &PostEditorParams{Model: "moss"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not on the server")
	assert.Empty(t, rec.requests())
}

func TestEditObject_MossEditor(t *testing.T) {
	t.Parallel()
	svc, rec, _ := objTestSetup(t, func() (string, error) { return "a red coffee mug", nil }, nil)
	mossLoraOnServer(t, svc, true)

	_, err := svc.EditObject(ObjectEditParams{
		ImageBase64: makePNGBase64(t, objTestSize, objTestSize),
		MaskBase64:  objValidMask(t),
		Op:          "remove",
		Editor:      &PostEditorParams{Model: "moss"},
	})
	require.NoError(t, err)
	require.Equal(t, 1, rec.img2imgCount())
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assertMossReferenceRequest(t, rec.reqs[0])
	assert.Contains(t, rec.reqs[0].Prompt, "a red coffee mug")
}

func TestEditObject_MossEditorNeedsLora(t *testing.T) {
	t.Parallel()
	svc, rec, _ := objTestSetup(t, func() (string, error) { return "a red coffee mug", nil }, nil)
	mossLoraOnServer(t, svc, false)

	_, err := svc.EditObject(ObjectEditParams{
		ImageBase64: makePNGBase64(t, objTestSize, objTestSize),
		MaskBase64:  objValidMask(t),
		Op:          "remove",
		Editor:      &PostEditorParams{Model: "moss"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not on the server")
	assert.Equal(t, 0, rec.img2imgCount())
}

func TestRepairImage_MossEditor(t *testing.T) {
	t.Parallel()
	svc, rec, _ := repSetup(t)
	mossLoraOnServer(t, svc, true)

	_, err := svc.RepairImage(RepairParams{
		ImageBase64: repSource(t, 256, 256),
		MaskBase64:  repMask(t, 256, 256, image.Rect(100, 100, 140, 140)),
		Strength:    0.8,
		Editor:      &PostEditorParams{Model: "moss"},
	})
	require.NoError(t, err)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	require.Len(t, rec.reqs, 1)
	assertMossReferenceRequest(t, rec.reqs[0])
	assert.Contains(t, rec.reqs[0].Prompt, repairPrompt)
}

func TestRepairImage_MossEditorNeedsLora(t *testing.T) {
	t.Parallel()
	svc, rec, _ := repSetup(t)
	mossLoraOnServer(t, svc, false)

	_, err := svc.RepairImage(RepairParams{
		ImageBase64: repSource(t, 256, 256),
		MaskBase64:  repMask(t, 256, 256, image.Rect(100, 100, 140, 140)),
		Strength:    0.8,
		Editor:      &PostEditorParams{Model: "moss"},
	})
	require.Error(t, err)
	assert.Contains(t, err.Error(), "not on the server")
	rec.mu.Lock()
	defer rec.mu.Unlock()
	assert.Empty(t, rec.reqs)
}

func TestStylistReferenceEdit_MossEditor(t *testing.T) {
	t.Parallel()
	db := openTestDB(t)
	rec := &mossEditRec{loraOK: true}
	svc := newTestService(t, db, &mockLLM{}, rec.mock(t))
	svc.ctx = t.Context()
	svc.sessions = &mockSessions{}

	_, err := svc.StylistReferenceEdit(makePNGBase64(t, 1024, 1536), "replace the jacket with a red coat", nil, &PostEditorParams{Model: "moss"})
	require.NoError(t, err)
	rec.mu.Lock()
	defer rec.mu.Unlock()
	require.Len(t, rec.reqs, 1)
	assertMossReferenceRequest(t, rec.reqs[0])
	assert.Contains(t, rec.reqs[0].Prompt, "replace the jacket with a red coat")
}
