package main

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/people"
	"github.com/Zazza/imagecaster/internal/serverclient"
)

func identityFilesServer(t *testing.T, uploaded *[]string) *httptest.Server {
	t.Helper()
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			_ = json.NewEncoder(w).Encode(map[string]any{"name": serverclient.ServerName, "version": "test", "status": "running", "features": []string{"person_without_lora"}})
			return
		}
		if r.Method != http.MethodPost || r.URL.Path != "/api/train/people/test_woman/identity" {
			http.Error(w, "unexpected "+r.Method+" "+r.URL.Path, http.StatusNotFound)
			return
		}
		if err := r.ParseMultipartForm(32 << 20); err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}
		for _, h := range r.MultipartForm.File["photos"] {
			*uploaded = append(*uploaded, filepath.Base(h.Filename))
		}
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"person": map[string]any{"name": "test_woman", "identity": true}})
	}))
}

func TestAddPersonIdentityFiles_Binding(t *testing.T) {
	t.Run("passes the files and the name through", func(t *testing.T) {
		a, _ := newTestApp(t)
		var uploaded []string
		ts := identityFilesServer(t, &uploaded)
		t.Cleanup(ts.Close)
		a.serverClient.SetBaseURL(ts.URL)
		dir := t.TempDir()
		files := []string{filepath.Join(dir, "late.jpg"), filepath.Join(dir, "notes.txt")}
		for i := range people.MinIdentityPhotos - 1 {
			files = append(files, filepath.Join(dir, "early"+string(rune('a'+i))+".png"))
		}
		for _, f := range files {
			require.NoError(t, os.WriteFile(f, []byte("x"), 0o644))
		}

		p, err := a.AddPersonIdentityFiles(files, "test_woman")

		require.NoError(t, err)
		require.NotNil(t, p)
		assert.Equal(t, "test_woman", p.Name)
		want := []string{"earlya.png", "earlyb.png", "earlyc.png", "earlyd.png", "late.jpg"}
		assert.Equal(t, want, uploaded, "photos only, in the service's order")
	})
	t.Run("not configured", func(t *testing.T) {
		a, _ := newTestApp(t)
		_, err := a.AddPersonIdentityFiles([]string{"/tmp/a.jpg"}, "test_woman")
		require.Error(t, err)
		assert.Contains(t, err.Error(), "не настроен")
	})
	t.Run("too few usable files: the files message, nothing is uploaded", func(t *testing.T) {
		a, _ := newTestApp(t)
		var uploaded []string
		ts := identityFilesServer(t, &uploaded)
		t.Cleanup(ts.Close)
		a.serverClient.SetBaseURL(ts.URL)

		p, err := a.AddPersonIdentityFiles([]string{"/tmp/missing-1.jpg", "/tmp/missing-2.jpg"}, "test_woman")

		require.ErrorIs(t, err, people.ErrIdentityFilesCount)
		assert.Nil(t, p)
		assert.Empty(t, uploaded)
	})
	t.Run("server error is translated as for the folder", func(t *testing.T) {
		a, _ := newTestApp(t)
		errTS := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			if r.URL.Path == "/" {
				_ = json.NewEncoder(w).Encode(map[string]any{"name": serverclient.ServerName, "version": "test", "status": "running", "features": []string{"person_without_lora"}})
				return
			}
			w.WriteHeader(http.StatusBadRequest)
			_, _ = w.Write([]byte(`{"error":{"code":"too_few_faces","message":"not enough faces"}}`))
		}))
		t.Cleanup(errTS.Close)
		a.serverClient.SetBaseURL(errTS.URL)
		dir := t.TempDir()
		var files []string
		for i := range people.MinIdentityPhotos {
			f := filepath.Join(dir, "face"+string(rune('a'+i))+".jpg")
			require.NoError(t, os.WriteFile(f, []byte("x"), 0o644))
			files = append(files, f)
		}

		_, err := a.AddPersonIdentityFiles(files, "test_woman")

		require.ErrorIs(t, err, people.ErrTooFewFaces)
	})
}

func TestPickedFacePhotos_CancelGivesEmptyList(t *testing.T) {
	t.Parallel()
	got, err := pickedFacePhotos(nil, nil)
	require.NoError(t, err)
	assert.NotNil(t, got, "a cancelled dialog must reach the page as an empty list, not null")
	assert.Empty(t, got)

	got, err = pickedFacePhotos([]string{"/photos/a.jpg", "/photos/b.png"}, nil)
	require.NoError(t, err)
	assert.Equal(t, []string{"/photos/a.jpg", "/photos/b.png"}, got)

	dialogErr := assert.AnError
	_, err = pickedFacePhotos(nil, dialogErr)
	assert.ErrorIs(t, err, dialogErr)
}
