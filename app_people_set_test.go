package main

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/serverclient"
)

type fakeSetRenamer struct {
	calls [][2]string
	err   error
}

func (f *fakeSetRenamer) RenamePersonPhotos(oldKey, newKey string) error {
	f.calls = append(f.calls, [2]string{oldKey, newKey})
	return f.err
}

func TestFollowSetKey(t *testing.T) {
	t.Parallel()
	lora := func(name, display string) serverclient.Person {
		return serverclient.Person{Name: name, DisplayName: display}
	}
	tests := []struct {
		name      string
		before    []serverclient.Person
		after     []serverclient.Person
		lora      string
		newKey    string
		wantCalls [][2]string
	}{
		{
			name:      "display name changed, old key gone",
			before:    []serverclient.Person{lora("mar_z", "Марина"), lora("ivan", "Иван")},
			after:     []serverclient.Person{lora("mar_z", "Ольга"), lora("ivan", "Иван")},
			lora:      "mar_z",
			newKey:    "Ольга",
			wantCalls: [][2]string{{"Марина", "Ольга"}},
		},
		{
			name:      "no display name before: key is the lora name",
			before:    []serverclient.Person{lora("mar_z", "")},
			after:     []serverclient.Person{lora("mar_z", "Марина")},
			lora:      "mar_z",
			newKey:    "Марина",
			wantCalls: [][2]string{{"mar_z", "Марина"}},
		},
		{
			name:      "display name cleared: new key is the lora name",
			before:    []serverclient.Person{lora("mar_z", "Марина")},
			after:     []serverclient.Person{lora("mar_z", "")},
			lora:      "mar_z",
			newKey:    "mar_z",
			wantCalls: [][2]string{{"Марина", "mar_z"}},
		},
		{
			name:   "another lora keeps the old key",
			before: []serverclient.Person{lora("mar_z", "Марина"), lora("mar_sdxl", "Марина")},
			after:  []serverclient.Person{lora("mar_z", "Ольга"), lora("mar_sdxl", "Марина")},
			lora:   "mar_z",
			newKey: "Ольга",
		},
		{
			name:   "another lora keeps the old key through its name",
			before: []serverclient.Person{lora("mar_z", "mar"), lora("mar", "")},
			after:  []serverclient.Person{lora("mar_z", "Марина"), lora("mar", "")},
			lora:   "mar_z",
			newKey: "Марина",
		},
		{
			name:   "key unchanged",
			before: []serverclient.Person{lora("mar_z", "Марина")},
			after:  []serverclient.Person{lora("mar_z", "Марина")},
			lora:   "mar_z",
			newKey: "Марина",
		},
		{
			name:   "lora not found before",
			before: []serverclient.Person{lora("ivan", "Иван")},
			after:  []serverclient.Person{lora("ivan", "Иван"), lora("mar_z", "Марина")},
			lora:   "mar_z",
			newKey: "Марина",
		},
		{
			name:   "empty lists",
			lora:   "mar_z",
			newKey: "Марина",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			st := &fakeSetRenamer{}
			require.NoError(t, followSetKey(st, tt.before, tt.after, tt.lora, tt.newKey))
			assert.Equal(t, tt.wantCalls, st.calls)
		})
	}
}

func TestFollowSetKey_RenameErrorReturned(t *testing.T) {
	t.Parallel()
	boom := errors.New("boom")
	st := &fakeSetRenamer{err: boom}
	err := followSetKey(st,
		[]serverclient.Person{{Name: "mar_z", DisplayName: "Марина"}},
		[]serverclient.Person{{Name: "mar_z", DisplayName: "Ольга"}},
		"mar_z", "Ольга")
	assert.ErrorIs(t, err, boom)
}
