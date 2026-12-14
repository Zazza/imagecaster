package serverclient

import (
	"net/http"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestClient_Install(t *testing.T) {
	t.Parallel()
	tests := []struct {
		name    string
		key     string
		status  int
		body    string
		wantErr string
		wantHit bool
	}{
		{name: "ok", key: "aitk", status: 200, body: `{"status":"started"}`, wantHit: true},
		{name: "server error text", key: "aitk", status: 409, body: `{"error":"NVIDIA GPU not found"}`, wantErr: "install failed: NVIDIA GPU not found", wantHit: true},
		{name: "status without json", key: "aitk", status: 500, body: `x`, wantErr: "install failed: status 500", wantHit: true},
		{name: "traversal rejected", key: "../admin", wantErr: "invalid path segment"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			t.Parallel()
			c, req, hits := scServer(t, tt.status, tt.body)
			err := c.Install(tt.key)
			if tt.wantHit {
				assert.Equal(t, http.MethodPost, req.method)
				assert.Equal(t, "/api/server/install/"+tt.key, req.path)
			} else {
				assert.Zero(t, hits.Load())
			}
			if tt.wantErr != "" {
				require.Error(t, err)
				assert.Contains(t, err.Error(), tt.wantErr)
				return
			}
			assert.NoError(t, err)
		})
	}
}
