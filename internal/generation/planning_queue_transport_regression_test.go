package generation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/kids"
	"github.com/Zazza/imagecaster/internal/llm"
	"github.com/Zazza/imagecaster/internal/logger"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	planningQueueHTTPWait          = time.Second
	planningQueueConfiguredThreads = 12
	planningQueueConfiguredContext = 32768
)

func planningQueueNativeService(t *testing.T, server *httptest.Server) *Service {
	t.Helper()
	db := openTestDB(t)
	client := llm.New(server.URL)
	client.SetConfigSource(func(string) llm.BackendConfig {
		return llm.BackendConfig{NumThread: planningQueueConfiguredThreads, NumCtx: planningQueueConfiguredContext, KeepAlive: "5m"}
	})
	return New(db, client, &plannerCapacitySD{}, &config.Config{}, t.TempDir(), &mockEmitter{}, kids.NewManager(db), &mockSessions{}, logger.New(nil))
}

func TestPlanningQueuePreservesNativeLLMRequestPolicy(t *testing.T) {
	type request struct {
		Think   *bool `json:"think"`
		Options struct {
			NumThread int `json:"num_thread"`
			NumCtx    int `json:"num_ctx"`
		} `json:"options"`
	}
	var received request
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		assert.Equal(t, "/api/chat", r.URL.Path, "queue wrapping must preserve native planning transport")
		require.NoError(t, json.NewDecoder(r.Body).Decode(&received))
		w.Header().Set("Content-Type", "application/json")
		_, _ = w.Write([]byte(`{"message":{"content":"plan"},"choices":[{"message":{"content":"plan"}}]}`))
	}))
	defer server.Close()
	svc := planningQueueNativeService(t, server).ForPlanningQueue(context.Background(), 1)
	text, err := llm.ForPlanning(svc.LLM()).Chat("planner", "system", "user", 0.2, 100)
	require.NoError(t, err)
	assert.Equal(t, "plan", text)
	assert.Equal(t, llm.PlanningContextTokens, received.Options.NumCtx)
	const threadCap = 4
	assert.Equal(t, threadCap, received.Options.NumThread)
	require.NotNil(t, received.Think)
	assert.False(t, *received.Think)
}

func TestPlanningQueueCancellationReachesNativeLLMRequest(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		var body map[string]any
		require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
		close(entered)
		select {
		case <-r.Context().Done():
		case <-release:
			w.Header().Set("Content-Type", "application/json")
			_, _ = w.Write([]byte(`{"message":{"content":"late plan"},"choices":[{"message":{"content":"late plan"}}]}`))
		}
	}))
	defer server.Close()
	defer close(release)
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()
	svc := planningQueueNativeService(t, server).ForPlanningQueue(ctx, 1)
	done := make(chan error, 1)
	go func() {
		_, err := llm.ForPlanning(svc.LLM()).Chat("planner", "system", "user", 0.2, 100)
		done <- err
	}()
	select {
	case <-entered:
	case <-time.After(planningQueueHTTPWait):
		t.Fatal("planning request did not start")
	}
	cancel()
	select {
	case err := <-done:
		require.ErrorIs(t, err, context.Canceled)
	case <-time.After(planningQueueHTTPWait):
		t.Fatal("cancelled queue job left a native LLM HTTP request running")
	}
}
