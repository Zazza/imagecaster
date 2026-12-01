package generation

import (
	"bytes"
	"encoding/base64"
	"errors"
	"fmt"
	"image"
	"strings"

	"github.com/Zazza/imagecaster/internal/bodyshape"
	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/faceguard"
	"github.com/Zazza/imagecaster/internal/filebrowser"
	"github.com/Zazza/imagecaster/internal/sd"
)

func kleinRefSpec() sd.ModelSpec {
	m := modelSpec(kleinLookModel)
	m.KleinReference = true
	return m
}

func (s *Service) kleinReferenceImg2Img(logPrefix string, onStart func(), req sd.Img2ImgRequest) (*sd.Txt2ImgResponse, error) {
	prof, _ := resolvePostEditor(nil, objectSteps)
	return s.postReferenceImg2Img(prof, logPrefix, onStart, req)
}

func (s *Service) postReferenceImg2Img(prof postEditorProfile, logPrefix string, onStart func(), req sd.Img2ImgRequest) (*sd.Txt2ImgResponse, error) {
	if err := s.requirePostEditorLoras(prof); err != nil {
		return nil, err
	}
	if err := s.sd.HealthCheck(); err != nil {
		return nil, fmt.Errorf("SD is not available: %w", err)
	}
	s.beginProgress()
	defer s.endProgress()
	if onStart != nil {
		onStart()
	}

	s.guard.EnsureHeadroom(prof.model, logPrefix)

	denoise := objectDenoise
	batchSize, batchCount := 1, 1
	req.SamplerName = kleinLookSampler
	req.Scheduler = prof.scheduler()
	req.Steps = prof.steps
	req.CfgScale = prof.cfg
	req.DenoisingStrength = &denoise
	req.BatchSize = &batchSize
	req.BatchCount = &batchCount
	req.Model = prof.referenceSpec()
	req.Prompt = prof.prompt(req.Prompt)
	if prof.family != "klein" {
		req.Width, req.Height = refEditWorkSize(prof.model, req.Width, req.Height)
	}

	resp, err := s.measuredImg2Img(req)
	if err != nil {
		if ierr := s.checkSDInterrupted(); ierr != nil {
			return nil, ierr
		}
		return nil, err
	}
	if resp == nil || len(resp.Images) == 0 {
		if ierr := s.checkSDInterrupted(); ierr != nil {
			return nil, ierr
		}
		return nil, fmt.Errorf("no image generated (%s)", logPrefix)
	}
	return resp, nil
}

func (s *Service) KleinEdit(imageBase64, instruction string, seed *int64) (*GenerateImageResult, error) {
	return s.kleinEdit(imageBase64, "", instruction, seed, nil)
}

func (s *Service) KleinTryOn(imageBase64, garmentBase64, instruction string, seed *int64) (*GenerateImageResult, error) {
	if garmentBase64 == "" {
		return nil, errors.New("garment image is required")
	}
	if len(garmentBase64) > MaxImageBase64Len {
		return nil, config.ImageTooLarge("garment image")
	}
	return s.kleinEdit(imageBase64, garmentBase64, strings.TrimSpace(tryOnTemplate+" "+instruction), seed, nil)
}

func (s *Service) KleinTryOnWorn(imageBase64, garmentBase64, instruction, wear string, seed *int64) (*GenerateImageResult, error) {
	wear = strings.TrimRight(strings.TrimSpace(wear), ".")
	if wear == "" {
		return s.KleinTryOn(imageBase64, garmentBase64, instruction, seed)
	}
	if garmentBase64 == "" {
		return nil, errors.New("garment image is required")
	}
	if len(garmentBase64) > MaxImageBase64Len {
		return nil, config.ImageTooLarge("garment image")
	}
	return s.kleinEdit(imageBase64, garmentBase64, strings.TrimSpace(fmt.Sprintf(tryOnWornTemplate, wear)+" "+instruction), seed, nil)
}

func (s *Service) KleinEffect(imageBase64, prompt string, strength float64) (*GenerateImageResult, error) {
	if strength <= 0 || strength > 1 {
		return nil, errors.New("effect strength must be in (0, 1]")
	}
	res, err := s.kleinEdit(imageBase64, "", prompt, nil, &strength)
	if err != nil {
		return nil, err
	}
	srcW, srcH := filebrowser.DecodeImageSize(imageBase64)
	gotW, _ := filebrowser.DecodeImageSize(res.Image)
	if srcW > 0 && srcH > 0 && gotW > 0 {
		res.Image = s.kleinUpscaleTo(res.Image, gotW, srcW, srcH, "effect")
	}
	return res, nil
}

func (s *Service) kleinEdit(imageBase64, refBase64, instruction string, seed *int64, denoise *float64) (*GenerateImageResult, error) {
	prof, _ := resolvePostEditor(nil, objectSteps)
	return s.referenceEdit(prof, imageBase64, refBase64, instruction, seed, denoise)
}

func (s *Service) StylistReferenceEdit(imageBase64, instruction string, seed *int64, editor *PostEditorParams) (*GenerateImageResult, error) {
	if editor == nil {
		return nil, errPostEditorModelRequired
	}
	prof, err := resolvePostEditor(editor, objectSteps)
	if err != nil {
		return nil, err
	}
	return s.referenceEdit(prof, imageBase64, "", instruction, seed, nil)
}

func (s *Service) referenceEdit(prof postEditorProfile, imageBase64, refBase64, instruction string, seed *int64, denoise *float64) (*GenerateImageResult, error) {
	if imageBase64 == "" {
		return nil, errors.New("image is required")
	}
	if len(imageBase64) > MaxImageBase64Len {
		return nil, config.ImageTooLarge("image")
	}
	instruction = strings.TrimSpace(instruction)
	if instruction == "" {
		return nil, errors.New("instruction is required")
	}
	instruction, err := s.kids.FilterInput(instruction)
	if err != nil {
		return nil, err
	}
	data, err := base64.StdEncoding.DecodeString(imageBase64)
	if err != nil {
		return nil, fmt.Errorf("decode image: %w", err)
	}
	cfg, _, err := image.DecodeConfig(bytes.NewReader(data))
	if err != nil {
		return nil, fmt.Errorf("parse image: %w", err)
	}
	width, height := alignLookSize(cfg.Width, cfg.Height)

	resp, err := s.postReferenceImg2Img(prof, "stylist", nil, sd.Img2ImgRequest{
		InitImages:        []string{imageBase64},
		RefImage:          refBase64,
		Prompt:            instruction,
		NegativePrompt:    s.kids.ApplyNegative(""),
		Width:             width,
		Height:            height,
		Seed:              seed,
		DenoisingStrength: denoise,
	})
	if err != nil {
		return nil, err
	}
	return &GenerateImageResult{
		Image:           resp.Images[0],
		Info:            resp.Info,
		EffectivePrompt: instruction,
	}, nil
}

func (s *Service) DescribeImage(imageBase64, prompt string) (string, error) {
	if imageBase64 == "" {
		return "", errors.New("image is required")
	}
	if len(imageBase64) > MaxImageBase64Len {
		return "", config.ImageTooLarge("image")
	}
	if err := s.visionLocal(); err != nil {
		return "", err
	}
	model := s.getAnalyzeModel()
	s.emitter.Emit("llm:status", map[string]string{"status": "thinking"})
	text, err := s.llm.AnalyzeImageDescribe(model, prompt, imageBase64, s.getMaxTokens())
	s.emitter.Emit("llm:status", map[string]string{"status": "done"})
	if err != nil {
		return "", err
	}
	return s.kids.FilterOutput(strings.TrimSpace(text)), nil
}

func (s *Service) BodyKeypoints(imageBase64 string) ([]bodyshape.Point, error) {
	det, ok := s.sd.(sd.BodyDetector)
	if !ok {
		return nil, errors.New("body keypoints are not supported by the SD client")
	}
	pts, err := det.BodyKeypoints(imageBase64)
	if err != nil {
		return nil, err
	}
	out := make([]bodyshape.Point, len(pts))
	for i, p := range pts {
		out[i] = bodyshape.Point{X: p.X, Y: p.Y}
	}
	return out, nil
}

func (s *Service) FaceLandmarks(imageBase64 string) ([]faceguard.Point, error) {
	det, ok := s.sd.(sd.FaceDetector)
	if !ok {
		return nil, errors.New("face landmarks are not supported by the SD client")
	}
	pts, err := det.FaceLandmarks(imageBase64)
	if err != nil {
		return nil, err
	}
	out := make([]faceguard.Point, len(pts))
	for i, p := range pts {
		out[i] = faceguard.Point{X: p.X, Y: p.Y}
	}
	return out, nil
}
