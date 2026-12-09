package people

import (
	"context"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/serverclient"
)

func caseMixedPeople() []serverclient.Person {
	return []serverclient.Person{
		{Name: "marina_test", Lora: "marina_test", DisplayName: "Марина", Base: "Z-Image", Identity: false},
		{Name: "marina_test_moss", Lora: "marina_test_moss", DisplayName: "марина", Base: "Moss-Image", Identity: true},
		{Name: "olga_sdxl", Lora: "olga_sdxl", DisplayName: "Ольга", Base: "SDXL"},
	}
}

func TestLorasByBase_CaseInsensitiveXR(t *testing.T) {
	t.Parallel()
	want := map[string]string{"Z-Image": "marina_test", "Moss-Image": "marina_test_moss"}
	for _, key := range []string{"Марина", "марина", "МАРИНА"} {
		t.Run(key, func(t *testing.T) {
			t.Parallel()
			assert.Equal(t, want, LorasByBase(caseMixedPeople(), key))
		})
	}
}

func TestFaceSwapName_CaseInsensitiveXR(t *testing.T) {
	t.Parallel()
	assert.Equal(t, "marina_test_moss", FaceSwapName(caseMixedPeople(), "Марина", []string{"Z-Image", "Moss-Image"}))
	assert.Equal(t, "marina_test_moss", FaceSwapName(caseMixedPeople(), "марина", []string{"Moss-Image"}))
	assert.Equal(t, "marina_test_moss", FaceSwapName(caseMixedPeople(), "Марина", []string{"Z-Image"}))
	assert.Equal(t, "", FaceSwapName(caseMixedPeople(), "Ольга", []string{"SDXL"}))
	assert.Equal(t, "marina_test_moss", IdentityName(caseMixedPeople(), "МАРИНА"))
	assert.Equal(t, "", IdentityName(caseMixedPeople(), "Ольга"))
}

func findPeople() []serverclient.Person {
	return []serverclient.Person{
		{Name: "anna", Lora: "anna", DisplayName: "Анна", Base: "Z-Image"},
		{Name: "alina", Lora: "alina", DisplayName: "anna", Base: "Z-Image"},
	}
}

func TestFind_ExactLoraWinsXR(t *testing.T) {
	t.Parallel()
	got, ok := Find(findPeople(), "anna")
	require.True(t, ok)
	assert.Equal(t, "Анна", got)
	assert.Equal(t, map[string]string{"Z-Image": "anna"}, LorasByBase(findPeople(), got))
}

func TestFind_DisplayCaseInsensitiveWhenNoExactLoraXR(t *testing.T) {
	t.Parallel()
	got, ok := Find(findPeople(), "ANNA")
	require.True(t, ok)
	assert.Equal(t, map[string]string{"Z-Image": "alina"}, LorasByBase(findPeople(), got))
}

func TestFind_NotFoundXR(t *testing.T) {
	t.Parallel()
	_, ok := Find(findPeople(), "Мария")
	assert.False(t, ok)
	_, ok = Find(nil, "anna")
	assert.False(t, ok)
}

func TestTrainReplace_DisplayReplaceXR(t *testing.T) {
	tests := []struct {
		name    string
		replace bool
	}{
		{"Train", false},
		{"TrainReplace", true},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearProxyEnv(t)
			dir := t.TempDir()
			makePhotos(t, dir, 12)
			api := &fakeAPI{submitJob: &serverclient.TrainJob{ID: "j1"}}
			s := New(api, func() string { return "http://192.168.1.184:8080" }, func() string { return "inst-1" })

			var err error
			if tt.replace {
				_, err = s.TrainReplace(context.Background(), dir, "marina", "Марина", "woman", "Z-Image", false)
			} else {
				_, err = s.Train(context.Background(), dir, "marina", "Марина", "woman", "Z-Image", false)
			}

			require.NoError(t, err)
			require.Len(t, api.submits, 1)
			assert.Equal(t, tt.replace, api.submits[0].DisplayReplace)
			assert.Equal(t, "Марина", api.submits[0].DisplayName)
			assert.Equal(t, "marina", api.submits[0].Name)
		})
	}
}
