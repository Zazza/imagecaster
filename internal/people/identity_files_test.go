package people

import (
	"context"
	"errors"
	"fmt"
	"net/http"
	"os"
	"path/filepath"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"

	"github.com/Zazza/imagecaster/internal/serverclient"
)

const identityFilesServerURL = "http://192.168.1.184:8080"

func junkFiles(t *testing.T, dir string, n int) []string {
	t.Helper()
	out := make([]string, 0, n+2)
	for i := 0; i < n; i++ {
		p := filepath.Join(dir, fmt.Sprintf("notes%03d.txt", i))
		writeFile(t, p, []byte("x"))
		out = append(out, p)
	}
	return append(out, filepath.Join(dir, "missing.jpg"), dir)
}

func TestAddIdentityFiles_CountAndServer(t *testing.T) {
	tests := []struct {
		name      string
		serverURL string
		photos    int
		junk      int
		apiErr    error
		wantCode  string
		wantErr   error
		wantCalls bool
	}{
		{name: "remote server refused", serverURL: "http://8.8.8.8:8080", photos: 6, wantErr: ErrNotLocal},
		{name: "too few files", serverURL: identityFilesServerURL, photos: MinIdentityPhotos - 1, wantErr: ErrIdentityFilesCount},
		{name: "junk does not make the count", serverURL: identityFilesServerURL, photos: MinIdentityPhotos - 1, junk: 6, wantErr: ErrIdentityFilesCount},
		{name: "too many files", serverURL: identityFilesServerURL, photos: MaxPhotos + 1, wantErr: ErrIdentityFilesCount},
		{name: "minimum uploads", serverURL: identityFilesServerURL, photos: MinIdentityPhotos, wantCalls: true},
		{name: "maximum uploads", serverURL: identityFilesServerURL, photos: MaxPhotos, wantCalls: true},
		{
			name: "too few faces", serverURL: identityFilesServerURL, photos: 8, wantCalls: true,
			apiErr: &serverclient.TrainAPIError{Status: http.StatusBadRequest, Code: "too_few_faces"}, wantErr: ErrTooFewFaces,
		},
		{
			name: "no face models", serverURL: identityFilesServerURL, photos: 8, wantCalls: true,
			apiErr: &serverclient.TrainAPIError{Status: http.StatusServiceUnavailable, Code: "face_models_missing"}, wantErr: ErrNoFaceModels,
		},
		{
			name: "other server error", serverURL: identityFilesServerURL, photos: 8, wantCalls: true,
			apiErr: &serverclient.TrainAPIError{Status: http.StatusConflict, Code: "not_found"}, wantCode: "not_found",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			clearProxyEnv(t)
			dir := t.TempDir()
			want := makePhotos(t, dir, tt.photos)
			api := &fakeAPI{identityErr: tt.apiErr}
			s := New(api, func() string { return tt.serverURL }, func() string { return "inst-1" })

			p, err := s.AddIdentityFiles(context.Background(), append(want, junkFiles(t, dir, tt.junk)...), "test_woman")

			switch {
			case tt.wantErr != nil:
				require.Error(t, err)
				assert.ErrorIs(t, err, tt.wantErr, "want %v, got %v", tt.wantErr, err)
				assert.Nil(t, p)
			case tt.wantCode != "":
				var apiErr *serverclient.TrainAPIError
				require.Error(t, err)
				require.ErrorAs(t, err, &apiErr)
				assert.Equal(t, tt.wantCode, apiErr.Code, "an unknown server code is passed through as before")
			default:
				require.NoError(t, err)
				require.NotNil(t, p)
				assert.True(t, p.Identity)
			}
			if tt.wantCalls {
				assert.Equal(t, "test_woman", api.identityName)
				assert.Equal(t, want, api.identityPhotos)
			} else {
				assert.Empty(t, api.identityPhotos)
			}
			if errors.Is(err, ErrIdentityFilesCount) {
				assert.NotContains(t, err.Error(), "в папке", "the user picked files, not a folder")
			}
		})
	}
}

func TestAddIdentityFiles_KeepsOnlyRegularPhotosSorted(t *testing.T) {
	clearProxyEnv(t)
	dir := t.TempDir()
	a, b := filepath.Join(dir, "a.PNG"), filepath.Join(dir, "b.jpg")
	c, d := filepath.Join(dir, "c.jpeg"), filepath.Join(dir, "d.JpG")
	e := filepath.Join(dir, "e.webp")
	for _, p := range []string{a, b, c, d, e} {
		writeFile(t, p, jpegBytes(t, 1))
	}
	folder := filepath.Join(dir, "folder.jpg")
	require.NoError(t, os.Mkdir(folder, 0o755))
	notes := filepath.Join(dir, "notes.txt")
	require.NoError(t, os.WriteFile(notes, []byte("x"), 0o644))
	link := filepath.Join(dir, "link.jpg")
	require.NoError(t, os.Symlink(a, link))
	api := &fakeAPI{}
	s := New(api, func() string { return identityFilesServerURL }, func() string { return "inst-1" })

	p, err := s.AddIdentityFiles(context.Background(), []string{notes, e, folder, c, link, a, a, d, b}, "test_woman")

	require.NoError(t, err)
	require.NotNil(t, p)
	assert.Equal(t, []string{a, b, c, d, e}, api.identityPhotos, "junk is dropped, the rest is sorted by path without duplicates")
	assert.Equal(t, "test_woman", api.identityName)
}
