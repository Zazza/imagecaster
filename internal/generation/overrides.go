package generation

import (
	"encoding/json"
	"regexp"
	"strings"

	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/sdnames"
)

const (
	maxOverrideSteps    = 150
	maxOverrideCfg      = 100.0
	maxOverrideClipSkip = 12
)

type PresetOverrides struct {
	Sampler      *string         `json:"sampler,omitempty"`
	ScheduleType *string         `json:"schedule_type,omitempty"`
	Steps        *int            `json:"steps,omitempty"`
	CfgScale     *float64        `json:"cfg_scale,omitempty"`
	ClipSkip     *int            `json:"clip_skip,omitempty"`
	ModelName    *string         `json:"model_name,omitempty"`
	Loras        *string         `json:"loras,omitempty"`
	Person       *PersonOverride `json:"person,omitempty"`
}

type PersonOverride struct {
	Name         string            `json:"name"`
	FaceSwap     bool              `json:"face_swap,omitempty"`
	Loras        map[string]string `json:"loras,omitempty"`
	FaceSwapName string            `json:"face_swap_name,omitempty"`
	Lora         *bool             `json:"lora,omitempty"`
}

var personNameRe = regexp.MustCompile(`^[a-z0-9_]{2,32}$`)

func validPerson(p *PersonOverride) bool {
	return p != nil && personNameRe.MatchString(p.Name)
}

func personLoraOff(p *PersonOverride) bool {
	return p != nil && p.Lora != nil && !*p.Lora
}

func LoraOff() *bool {
	v := false
	return &v
}

func addPersonLora(lorasJSON string, p *PersonOverride) (string, bool) {
	var loras []preset.LoRAEntry
	if lorasJSON != "" {
		if err := json.Unmarshal([]byte(lorasJSON), &loras); err != nil {
			return lorasJSON, false
		}
	}
	loras = append(loras, preset.LoRAEntry{Name: p.Name, Weight: 1})
	data, err := json.Marshal(loras)
	if err != nil {
		return lorasJSON, false
	}
	return string(data), true
}

func OverrideModelName(ov *PresetOverrides) string {
	if ov == nil || ov.ModelName == nil {
		return ""
	}
	return *ov.ModelName
}

func ApplyPresetOverrides(p *preset.Preset, ov *PresetOverrides) {
	if p == nil || ov == nil {
		return
	}
	if ov.Sampler != nil {
		if v := strings.TrimSpace(*ov.Sampler); v != "" {
			s, embedded, ok := sdnames.SplitSampler(v)
			if ok {
				p.Sampler = s
				if embedded != "" && (ov.ScheduleType == nil || strings.TrimSpace(*ov.ScheduleType) == "") {
					p.ScheduleType = embedded
				}
			}
		}
	}
	if ov.ScheduleType != nil {
		if v := strings.TrimSpace(*ov.ScheduleType); v != "" {
			if sc, ok := sdnames.Scheduler(v); ok {
				p.ScheduleType = sc
			}
		}
	}
	if ov.Steps != nil && *ov.Steps > 0 {
		steps := *ov.Steps
		if steps > maxOverrideSteps {
			steps = maxOverrideSteps
		}
		p.Steps = steps
	}
	if ov.CfgScale != nil && *ov.CfgScale > 0 {
		cfg := *ov.CfgScale
		if cfg > maxOverrideCfg {
			cfg = maxOverrideCfg
		}
		p.CfgScale = cfg
	}
	if ov.ClipSkip != nil && *ov.ClipSkip > 0 {
		clipSkip := *ov.ClipSkip
		if clipSkip > maxOverrideClipSkip {
			clipSkip = maxOverrideClipSkip
		}
		p.ClipSkip = &clipSkip
	}
	if ov.ModelName != nil {
		if v := strings.TrimSpace(*ov.ModelName); v != "" {
			p.ModelName = v
		}
	}
	if ov.Loras != nil && *ov.Loras != "" {
		p.Loras = *ov.Loras
	}
	if validPerson(ov.Person) && !personLoraOff(ov.Person) {
		if loras, ok := addPersonLora(p.Loras, ov.Person); ok {
			p.Loras = loras
		}
	}
}
