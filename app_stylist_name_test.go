package main

import (
	"context"
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/Zazza/imagecaster/internal/stylist"
)

type snPipes map[int64]struct {
	name   string
	models []string
}

func (p snPipes) PipelineModels(id int64) (string, []string, error) {
	v, ok := p[id]
	if !ok {
		return "", nil, errors.New("пайплайн не найден")
	}
	return v.name, v.models, nil
}

func snPerson(lora, base, display string, identity bool) serverclient.Person {
	return serverclient.Person{Name: lora, Lora: lora, Base: base, DisplayName: display, Gender: "woman", Identity: identity}
}

func snMarina(zID, fluxID bool) spPeople {
	return spPeople{list: []serverclient.Person{
		snPerson("marina_test", "Z-Image", "Марина", zID),
		snPerson("marina_test_moss", "Moss-Image", "Марина", false),
		snPerson("marina_test_flux1", "Flux.1", "Марина", fluxID),
		snPerson("ivan_x", "SDXL", "", false),
	}}
}

func snPipesAll() snPipes {
	return snPipes{
		7: {name: "Z→SDXL→Flux", models: []string{stylist.Models["Z-Image"].Model, stylist.Models["SDXL"].Model, stylist.Models["Flux.1"].Model}},
		8: {name: "Только SDXL", models: []string{stylist.Models["SDXL"].Model}},
	}
}

func snReq(person, base string, pipeline int64, faceSwap bool) StylistShootRequest {
	return StylistShootRequest{
		Person: person, Base: base, Pipeline: pipeline, FaceSwap: faceSwap, Appearance: "a woman",
		Series: []stylist.Series{spSeries(stylist.Shot{Pose: "Анфас", Prompt: "facing camera"})},
	}
}

func TestStylistShootName_ByBase(t *testing.T) {
	tests := []struct {
		name      string
		people    spPeople
		req       StylistShootRequest
		wantErr   []string
		wantLora  string
		wantBase  string
		wantModel string
	}{
		{"name with several bases requires base", snMarina(false, false), snReq("Марина", "", 0, false), []string{"Z-Image", "Moss-Image", "Flux.1"}, "", "", ""},
		{"name with base", snMarina(false, false), snReq("Марина", "Flux.1", 0, false), nil, "marina_test_flux1", "Flux.1", stylist.Models["Flux.1"].Model},
		{"name with other base", snMarina(false, false), snReq("Марина", "Moss-Image", 0, false), nil, "marina_test_moss", "Moss-Image", stylist.Models["Moss-Image"].Model},
		{"name with base without lora", snMarina(false, false), snReq("Марина", "SDXL", 0, false), []string{"SDXL"}, "", "", ""},
		{"single lora needs no base", spPeople{list: []serverclient.Person{snPerson("olga_z", "Z-Image", "Ольга", false)}}, snReq("Ольга", "", 0, false), nil, "olga_z", "Z-Image", stylist.Models["Z-Image"].Model},
		{"lora without name by lora name", snMarina(false, false), snReq("ivan_x", "", 0, false), nil, "ivan_x", "SDXL", stylist.Models["SDXL"].Model},
		{"unknown name", snMarina(false, false), snReq("Мария", "", 0, false), []string{"Мария"}, "", "", ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := &spQueue{}
			_, err := stylistShoot(context.Background(), tt.people, snPipesAll(), q, false, tt.req)
			if tt.wantErr != nil {
				require.Error(t, err)
				for _, s := range tt.wantErr {
					assert.Contains(t, err.Error(), s)
				}
				assert.Empty(t, q.jobs)
				return
			}
			require.NoError(t, err)
			require.Len(t, q.jobs, 1)
			p := q.jobs[0].params
			assert.Equal(t, tt.wantLora, p.Person)
			assert.Equal(t, tt.wantBase, p.Base)
			assert.Equal(t, tt.wantModel, p.Model)
			assert.Contains(t, p.Prompt, "<lora:"+tt.wantLora+":1>")
			assert.Zero(t, p.Pipeline)
			assert.Empty(t, p.PersonLoras)
		})
	}
}

func TestStylistShootName_Pipeline(t *testing.T) {
	tests := []struct {
		name     string
		people   spPeople
		pipeline int64
		faceSwap bool
		wantErr  bool
		wantSwap bool
		swapName string
	}{
		{"loras on z and flux, identity on flux", snMarina(false, true), 7, true, false, true, "marina_test_flux1"},
		{"identity on both, first by step order", snMarina(true, true), 7, true, false, true, "marina_test"},
		{"no identity, no face swap", snMarina(false, false), 7, true, false, false, ""},
		{"checkbox off, no face swap", snMarina(true, true), 7, false, false, false, ""},
		{"no step with lora", snMarina(true, true), 8, true, true, false, ""},
		{"unknown pipeline", snMarina(true, true), 99, true, true, false, ""},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			q := &spQueue{}
			_, err := stylistShoot(context.Background(), tt.people, snPipesAll(), q, false, snReq("Марина", "", tt.pipeline, tt.faceSwap))
			if tt.wantErr {
				require.Error(t, err)
				assert.Empty(t, q.jobs)
				return
			}
			require.NoError(t, err)
			require.Len(t, q.jobs, 1)
			p := q.jobs[0].params
			assert.Equal(t, tt.pipeline, p.Pipeline)
			assert.Equal(t, "Z→SDXL→Flux", p.PipelineName)
			assert.Equal(t, map[string]string{"Z-Image": "marina_test", "Flux.1": "marina_test_flux1"}, p.PersonLoras)
			assert.NotContains(t, p.Prompt, "<lora:")
			assert.Equal(t, tt.wantSwap, p.FaceSwap)
			if tt.wantSwap {
				assert.Equal(t, tt.swapName, p.FaceSwapName)
			}
		})
	}
}

func TestStylistShootName_PipelineWithoutLookup(t *testing.T) {
	q := &spQueue{}
	_, err := stylistShoot(context.Background(), snMarina(true, true), nil, q, false, snReq("Марина", "", 7, true))
	require.Error(t, err)
	assert.Empty(t, q.jobs)
}
