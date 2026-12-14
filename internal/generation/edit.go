package generation

import (
	"encoding/json"
	"errors"
	"fmt"
	"math"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"unicode"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/filebrowser"
	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/sd"
	"github.com/Zazza/imagecaster/internal/serverclient"
)

const (
	kleinLookModel        = "flux-2-klein-4b"
	tryOnTemplate         = "Replace the clothes of the person in the first image with the clothes shown in the second image, reproducing their exact color, pattern, material, length, cut and details; remove any of the old clothes that the new ones replace. Keep the face, hair, body, pose and background of the first image unchanged. Do not take the face or hair from the second image."
	tryOnWornTemplate     = "Replace the clothes of the person in the first image with the clothes shown in the second image, reproducing their color, pattern, material and cut, but worn differently than in the second image: %s. Remove any of the old clothes that the new ones replace. Keep the face, hair, body, pose and background of the first image unchanged. Do not take the face or hair from the second image."
	editSampler           = "euler"
	editScheduler         = "simple"
	editDenoise           = 1.0
	editAlign             = 16
	editMaxDim            = 2048
	editLabelMax          = 60
	editMaxInstructionLen = 2000
	editMaxLoras          = 8
	editMaxLoraWeight     = 2.0
	editMaxLoraNameLen    = 200
	flux3EditSteps        = 16
	editDefaultLoraWeight = 0.6
	kleinEditSteps        = 8
	kleinEditCfgScale     = 1.0
	qwenEditModel         = "qwen_image_2.1-Q8_0"
	qwenEditSteps         = 20
	qwenEditCfgScale      = 6.0
	qwenAlign             = 32
	mossEditModel         = "moss_image_sft_bf16"
	mossEditSteps         = 20
	mossEditCfgScale      = 3.0
	mossEditScheduler     = "discrete"
	mossEditLoraName      = "armV5-moss-edit-lora"
	mossEditLoraWeight    = 1.0

	editPromptSuffix = ". Keep the person, face, pose, background and composition unchanged, and keep the original lighting and color palette so the new clothing matches the photo."

	mossTEModule   = "qwen35_9b_int8_convrot.safetensors"
	mossVAEModule  = "flux2-vae_small.safetensors"
	kleinTEModule  = "qwen_3_4b.safetensors"
	kleinVAEModule = "flux2-klein-vae.safetensors"
)

var loraTagPrefixRe = regexp.MustCompile(`(?i)<lora:`)

var mossModules = []string{mossTEModule, mossVAEModule}
var kleinModules = []string{kleinTEModule, kleinVAEModule}

func isVisionModule(filename string) bool {
	return strings.Contains(strings.ToLower(filename), "mmproj")
}

func catalogModules(model string, vision bool) []string {
	catalog, err := serverclient.LoadCatalog()
	if err != nil {
		return []string{}
	}
	m := catalog.FindSDModelOrVariant(model)
	if m == nil {
		return []string{}
	}
	files := []string{}
	for _, mod := range m.Modules {
		if isVisionModule(mod.Filename) == vision {
			files = append(files, mod.Filename)
		}
	}
	return files
}

func modulesForModel(model string) []string {
	if config.ModelMatchesCSV(model, "moss") {
		return mossModules
	}
	if config.IsFlux2Klein(model) {
		return kleinModules
	}
	files := catalogModules(model, false)
	if ModelBase(model) == "Qwen-Image" {
		files = append(files, catalogModules(model, true)...)
	}
	return files
}

func withReference(spec sd.ModelSpec) sd.ModelSpec {
	spec.KleinReference = true
	if vision := catalogModules(spec.Checkpoint, true); len(vision) > 0 {
		modules := append([]string{}, spec.Modules...)
		for _, mod := range vision {
			if !slices.Contains(modules, mod) {
				modules = append(modules, mod)
			}
		}
		spec.Modules = modules
	}
	return spec
}

func withEditReference(spec sd.ModelSpec) sd.ModelSpec {
	ref := withReference(spec)
	if config.ModelMatchesCSV(spec.Checkpoint, "moss") {
		ref.KleinReference = false
		ref.MossReference = true
	}
	return ref
}

func alignTo(w, h, align int) (int, int) {
	w = w / align * align
	h = h / align * align
	if w < 64 {
		w = 64
	}
	if h < 64 {
		h = 64
	}
	return w, h
}

func refEditWorkSize(model string, w, h int) (int, int) {
	w, h = kleinWorkSize(w, h)
	if config.IsQwenImage(model) {
		w, h = alignTo(w, h, qwenAlign)
	}
	return w, h
}

type EditImageParams struct {
	Editor               *PostEditorParams  `json:"editor,omitempty"`
	ImageBase64          string             `json:"image_base64"`
	ReferenceImageBase64 string             `json:"reference_image_base64,omitempty"`
	Instruction          string             `json:"instruction"`
	StylePresetID        int64              `json:"style_preset_id,omitempty"`
	StyleTags            bool               `json:"style_tags,omitempty"`
	Loras                []preset.LoRAEntry `json:"loras,omitempty"`
	OutputMode           string             `json:"output_mode,omitempty"`
	ResolutionID         *int64             `json:"resolution_id,omitempty"`
	Seed                 *int64             `json:"seed,omitempty"`
	Model                string             `json:"model,omitempty"`
}

type editModelProfile struct {
	model  string
	family string
	steps  int
	cfg    float64
}

func resolveEditModel(model string) (editModelProfile, error) {
	switch model {
	case "", "klein":
		return editModelProfile{model: kleinLookModel, family: "klein", steps: kleinEditSteps, cfg: kleinEditCfgScale}, nil
	case "qwen":
		return editModelProfile{model: qwenEditModel, family: "qwen-image,qwen_image", steps: qwenEditSteps, cfg: qwenEditCfgScale}, nil
	case "moss":
		return editModelProfile{model: mossEditModel, family: "moss", steps: mossEditSteps, cfg: mossEditCfgScale}, nil
	}
	if strings.ContainsAny(model, `/\`) || strings.TrimSpace(model) != model {
		return editModelProfile{}, fmt.Errorf("unsupported editor model %q", truncateRunes(model, editLabelMax))
	}
	catalog, err := serverclient.LoadCatalog()
	if err != nil {
		return editModelProfile{}, fmt.Errorf("load editor catalog: %w", err)
	}
	m := catalog.FindSDModelOrVariant(model)
	if m != nil && catalogEditorName(model, m) {
		prof := editModelProfile{model: model}
		switch m.Name {
		case kleinLookModel:
			prof.family, prof.steps, prof.cfg = "klein", kleinEditSteps, kleinEditCfgScale
		case "flux3-image-klein-Q8_0":
			prof.family, prof.steps, prof.cfg = "flux3", flux3EditSteps, kleinEditCfgScale
		case qwenEditModel:
			prof.family, prof.steps, prof.cfg = "qwen-image,qwen_image", qwenEditSteps, qwenEditCfgScale
		case mossEditModel:
			prof.family, prof.steps, prof.cfg = "moss", mossEditSteps, mossEditCfgScale
		default:
			return editModelProfile{}, fmt.Errorf("unsupported editor model %q", truncateRunes(model, editLabelMax))
		}
		return prof, nil
	}
	return editModelProfile{}, fmt.Errorf("unsupported editor model %q", truncateRunes(model, editLabelMax))
}

func editSchedulerFor(family string) string {
	if family == "moss" {
		return mossEditScheduler
	}
	return editScheduler
}

func appendMossEditLora(loras []preset.LoRAEntry) ([]preset.LoRAEntry, error) {
	for _, l := range loras {
		if strings.EqualFold(strings.TrimSpace(l.Name), mossEditLoraName) {
			return loras, nil
		}
	}
	if len(loras) >= editMaxLoras {
		return nil, fmt.Errorf("too many loras with Moss: the edit LoRA takes one slot, so at most %d own loras (got %d)", editMaxLoras-1, len(loras))
	}
	return append(loras, preset.LoRAEntry{Name: mossEditLoraName, Weight: mossEditLoraWeight}), nil
}

func (s *Service) requireMossEditLora() error {
	loras, err := s.sd.GetLoRAs()
	if err != nil {
		return fmt.Errorf("check Moss edit lora: %w", err)
	}
	for _, l := range loras {
		if strings.EqualFold(strings.TrimSuffix(l.Name, filepath.Ext(l.Name)), mossEditLoraName) {
			return nil
		}
	}
	return fmt.Errorf("%s is not on the server — download it in Catalog (Moss edit needs this LoRA, otherwise the photo is redrawn instead of edited)", mossEditLoraName+".safetensors")
}

func removeMossEditLora(loras []preset.LoRAEntry) []preset.LoRAEntry {
	out := make([]preset.LoRAEntry, 0, len(loras))
	for _, l := range loras {
		if !strings.EqualFold(strings.TrimSpace(l.Name), mossEditLoraName) {
			out = append(out, l)
		}
	}
	return out
}

type editStyle struct {
	presetID int64
	tags     string
	loras    []preset.LoRAEntry
}

func buildEditPrompt(instruction string, styleTags string, loras []preset.LoRAEntry) string {
	var b strings.Builder
	for _, l := range loras {
		b.WriteString(fmt.Sprintf(" <lora:%s:%g>", l.Name, l.Weight))
	}
	if styleTags != "" {
		b.WriteString(" " + styleTags + ". ")
	}
	b.WriteString("Change only " + instruction + editPromptSuffix)
	return b.String()
}

func sanitizeEditLoras(loras []preset.LoRAEntry) ([]preset.LoRAEntry, error) {
	if len(loras) == 0 {
		return nil, nil
	}
	if len(loras) > editMaxLoras {
		return nil, fmt.Errorf("too many loras (max %d)", editMaxLoras)
	}
	out := make([]preset.LoRAEntry, 0, len(loras))
	for _, l := range loras {
		name := strings.TrimSpace(l.Name)
		if name == "" {
			return nil, errors.New("lora name is required")
		}
		if strings.ContainsAny(name, "<>:") || strings.ContainsFunc(name, unicode.IsControl) {
			return nil, fmt.Errorf("invalid lora name %q", truncateRunes(name, 40))
		}
		if len([]rune(name)) > editMaxLoraNameLen {
			return nil, fmt.Errorf("lora name too long (max %d characters)", editMaxLoraNameLen)
		}
		w := l.Weight
		if math.IsNaN(w) || math.IsInf(w, 0) {
			w = editDefaultLoraWeight
		}
		if w < 0 {
			w = 0
		}
		if w > editMaxLoraWeight {
			w = editMaxLoraWeight
		}
		out = append(out, preset.LoRAEntry{Name: name, Weight: w})
	}
	return out, nil
}

func sanitizeStyleTags(tags string) string {
	tags = loraTagPrefixRe.ReplaceAllString(stripAngleTags(tags), "")
	tags = strings.TrimSpace(strings.Trim(tags, ", \n\r\t"))
	if len([]rune(tags)) > editMaxInstructionLen {
		tags = truncateRunes(tags, editMaxInstructionLen)
	}
	return tags
}

func (s *Service) loadEditStyle(presetID int64, family string) (*editStyle, error) {
	if presetID <= 0 {
		return nil, nil
	}
	p, err := s.db.Get(presetID)
	if err != nil {
		return nil, fmt.Errorf("style preset not found: %w", err)
	}
	if !config.ModelMatchesCSV(p.ModelName, family) {
		return nil, fmt.Errorf("style preset %q must use a %s model, got %q", p.Name, family, p.ModelName)
	}
	st := &editStyle{
		presetID: p.ID,
		tags:     sanitizeStyleTags(p.Prompt),
	}
	if p.Loras != "" {
		var loras []preset.LoRAEntry
		if err := json.Unmarshal([]byte(p.Loras), &loras); err != nil {
			s.log.Warn("edit style %q: invalid loras json, ignoring: %s", p.Name, err)
		} else {
			for _, l := range loras {
				if strings.Contains(strings.ToLower(l.Name), "dmd") {
					s.log.Info("edit style %q: skip lora %q (distillation loras degrade edit quality)", p.Name, l.Name)
					continue
				}
				st.loras = append(st.loras, l)
			}
		}
	}
	return st, nil
}

func stripAngleTags(s string) string {
	var b strings.Builder
	for {
		i := strings.IndexByte(s, '<')
		if i < 0 {
			b.WriteString(s)
			return b.String()
		}
		j := strings.IndexByte(s[i:], '>')
		if j < 0 {
			b.WriteString(s)
			return b.String()
		}
		b.WriteString(s[:i])
		s = s[i+j+1:]
	}
}

func truncateRunes(s string, max int) string {
	if max <= 0 {
		return ""
	}
	runes := []rune(s)
	if len(runes) <= max {
		return s
	}
	return string(runes[:max])
}

func alignEditSize(w, h int) (int, int) {
	return alignEditSizeCapped(w, h, editMaxDim)
}

func alignEditSizeCapped(w, h, maxDim int) (int, int) {
	if w > maxDim || h > maxDim {
		scale := float64(maxDim) / float64(max(w, h))
		w = int(float64(w) * scale)
		h = int(float64(h) * scale)
	}
	w = w / editAlign * editAlign
	h = h / editAlign * editAlign
	if w < 64 {
		w = 64
	}
	if h < 64 {
		h = 64
	}
	return w, h
}

func (s *Service) EditImage(params EditImageParams) (*GenerateImageResult, error) {
	if params.Editor != nil {
		if strings.TrimSpace(params.Editor.Model) == "" {
			return nil, errPostEditorModelRequired
		}
		params.Model = params.Editor.Model
		params.Loras = params.Editor.Loras
	}
	if params.ImageBase64 == "" {
		return nil, fmt.Errorf("image is required")
	}
	prof, err := resolveEditModel(params.Model)
	if err != nil {
		return nil, err
	}
	if len(params.ImageBase64) > MaxImageBase64Len {
		return nil, config.ImageTooLarge("image")
	}
	if len(params.ReferenceImageBase64) > MaxImageBase64Len {
		return nil, config.ImageTooLarge("reference image")
	}
	instruction := strings.TrimSpace(stripAngleTags(params.Instruction))
	instruction = loraTagPrefixRe.ReplaceAllString(instruction, "")
	if instruction == "" {
		return nil, fmt.Errorf("instruction is required")
	}
	if len([]rune(instruction)) > editMaxInstructionLen {
		return nil, fmt.Errorf("instruction too long (max %d characters)", editMaxInstructionLen)
	}
	var filterErr error
	instruction, filterErr = s.kids.FilterInput(instruction)
	if filterErr != nil {
		return nil, filterErr
	}
	if params.OutputMode != "" && params.OutputMode != "standard" && params.OutputMode != "quality" {
		return nil, fmt.Errorf("output_mode must be standard or quality")
	}
	if params.OutputMode == "quality" && (params.ResolutionID == nil || *params.ResolutionID <= 0) {
		return nil, fmt.Errorf("quality output mode requires resolution")
	}
	style, err := s.loadEditStyle(params.StylePresetID, prof.family)
	if err != nil {
		return nil, err
	}
	combinedLoras := params.Loras
	if style != nil && params.Editor == nil {
		if len(style.loras)+len(params.Loras) > editMaxLoras {
			return nil, fmt.Errorf("too many loras: style %d + own %d > max %d", len(style.loras), len(params.Loras), editMaxLoras)
		}
		combinedLoras = append(append([]preset.LoRAEntry{}, style.loras...), params.Loras...)
	}
	loras, err := sanitizeEditLoras(combinedLoras)
	if err != nil {
		return nil, err
	}
	if prof.family == "moss" {
		loras, err = appendMossEditLora(loras)
		if err != nil {
			return nil, err
		}
		if err := s.requireMossEditLora(); err != nil {
			return nil, err
		}
	}

	if err := s.sd.HealthCheck(); err != nil {
		return nil, fmt.Errorf("SD is not available: %w", err)
	}
	s.beginProgress()
	defer s.endProgress()

	s.guard.EnsureHeadroom(prof.model, "edit")

	spec := modelSpec(prof.model)
	refSpec := withEditReference(spec)

	srcW, srcH := filebrowser.DecodeImageSize(params.ImageBase64)
	if srcW <= 0 || srcH <= 0 {
		return nil, errors.New("decode image size: invalid image")
	}
	width, height := kleinImg2ImgSize(srcW, srcH)
	workW, workH := refEditWorkSize(prof.model, srcW, srcH)

	styleTags := ""
	if style != nil && params.StyleTags {
		styleTags = style.tags
	}
	prompt := buildEditPrompt(instruction, styleTags, loras)
	batchSize := 1
	batchCount := 1
	denoise := editDenoise

	editPrompt := prompt
	if params.ReferenceImageBase64 != "" {
		editPrompt = tryOnTemplate + " " + prompt
	}
	baseReq := sd.Img2ImgRequest{
		Model:             refSpec,
		InitImages:        []string{params.ImageBase64},
		RefImage:          params.ReferenceImageBase64,
		Prompt:            editPrompt,
		NegativePrompt:    s.kids.ApplyNegative(""),
		SamplerName:       editSampler,
		Scheduler:         editSchedulerFor(prof.family),
		Steps:             prof.steps,
		CfgScale:          prof.cfg,
		Width:             workW,
		Height:            workH,
		Seed:              params.Seed,
		DenoisingStrength: &denoise,
		BatchSize:         &batchSize,
		BatchCount:        &batchCount,
	}
	resp, err := s.measuredImg2Img(baseReq)
	if err != nil {
		if ierr := s.checkSDInterrupted(); ierr != nil {
			return nil, ierr
		}
		return nil, err
	}
	if len(resp.Images) == 0 {
		if ierr := s.checkSDInterrupted(); ierr != nil {
			return nil, ierr
		}
		return nil, errors.New("no image generated (edit)")
	}

	finalImage := resp.Images[0]
	finalImage = s.kleinUpscaleTo(finalImage, workW, width, height, "edit klein")
	finalInfo := resp.Info
	upscaleSkipped := false
	redenoiseSkipped := false
	if params.OutputMode == "quality" {
		{
			qualityPrompt := prompt
			if prof.family == "moss" {
				qualityPrompt = buildEditPrompt(instruction, styleTags, removeMossEditLora(loras))
			}
			qualityReq := sd.Txt2ImgRequest{
				Model:          spec,
				Prompt:         qualityPrompt,
				NegativePrompt: s.kids.ApplyNegative(""),
				SamplerName:    editSampler,
				Scheduler:      editScheduler,
				Steps:          prof.steps,
				CfgScale:       prof.cfg,
				Width:          width,
				Height:         height,
				Seed:           params.Seed,
			}
			qImg, qInfo, qUpSkipped, qRdSkipped, qErr := s.editQualityPostProcess(finalImage, qualityReq, width, height, params.ResolutionID)
			if qErr != nil {
				return nil, qErr
			}
			finalImage = qImg
			if qInfo != nil {
				finalInfo = qInfo
			}
			upscaleSkipped = qUpSkipped
			redenoiseSkipped = qRdSkipped
		}
	}

	genMeta := &preset.GenerationMeta{
		Label: "Edit: " + truncateRunes(instruction, editLabelMax),
		Model: prof.model,
	}
	if style != nil {
		pid := style.presetID
		genMeta.PresetID = &pid
	}
	if params.OutputMode == "quality" {
		var lorasJSON string
		if len(loras) > 0 {
			if b, merr := json.Marshal(loras); merr == nil {
				lorasJSON = string(b)
			}
		}
		genMeta.Chain = buildQualityChain(preset.StepMeta{
			Op:      "base",
			Model:   prof.model,
			Denoise: &denoise,
			Loras:   lorasJSON,
		}, upscaleSkipped, redenoiseSkipped)
	}

	result := &GenerateImageResult{
		Image:                   finalImage,
		Parameters:              resp.Parameters,
		Info:                    finalInfo,
		EffectivePrompt:         editPrompt,
		QualityUpscaleSkipped:   upscaleSkipped,
		QualityRedenoiseSkipped: redenoiseSkipped,
	}
	result.SessionItemID = s.sessions.AddToSession(finalImage, finalInfo, "edit", genMeta)
	return result, nil
}

func (s *Service) editQualityPostProcess(base64Img string, req sd.Txt2ImgRequest, srcW, srcH int, resolutionID *int64) (string, json.RawMessage, bool, bool, error) {
	fitW, fitH := s.fitImageToResolution(srcW, srcH, resolutionID)
	targetW, targetH := alignEditSize(fitW, fitH)
	return s.qualityUpscaleRedenoise(base64Img, req, srcW, srcH, targetW, targetH, "edit quality")
}
