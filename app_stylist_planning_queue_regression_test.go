package main

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/Zazza/imagecaster/internal/llm"
	"github.com/Zazza/imagecaster/internal/queue"
	"github.com/Zazza/imagecaster/internal/sd"
	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/Zazza/imagecaster/internal/stylist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const planningQueueTestWait = 3 * time.Second

func planningQueueApp(t *testing.T, handlers ...http.HandlerFunc) (*App, *queue.Store, *atomic.Int32) {
	t.Helper()
	var requests atomic.Int32
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		requests.Add(1)
		if len(handlers) > 0 {
			handlers[0](w, r)
			return
		}
		http.Error(w, "planner unavailable", http.StatusServiceUnavailable)
	}))
	t.Cleanup(server.Close)
	_, db := newTestApp(t)
	cfg := &config.Config{DBPath: t.TempDir() + "/presets.db", LLMUrl: server.URL, SDUrl: server.URL, SDPromptModel: "hf.co/GitMylo/nsfwcaption-qwen3-vl-8b-v3-gguf:Q4_K_M"}
	app := NewApp(db, llm.New(server.URL), sd.New(server.URL), serverclient.NewClient(), cfg)
	store := queue.NewStore(db.DB())
	proc := queue.NewProcessor(app.gen, nil, store, t.TempDir(), collectionTestEmitter{})
	app.queueSvc = queue.NewService(store, proc, collectionTestEmitter{})
	app.queueSvc.Handle(queue.JobStylistPlan, app.stylistPlanningHandler())
	return app, store, &requests
}

func TestStylistPlanningRunningNativeRequestStopsOnCancelAndShutdown(t *testing.T) {
	for _, stop := range []string{"cancel", "shutdown"} {
		t.Run(stop, func(t *testing.T) {
			entered, requestStopped, release := make(chan struct{}), make(chan struct{}), make(chan struct{})
			app, store, _ := planningQueueApp(t, func(w http.ResponseWriter, r *http.Request) {
				assert.Equal(t, "/api/chat", r.URL.Path)
				var body map[string]any
				require.NoError(t, json.NewDecoder(r.Body).Decode(&body))
				close(entered)
				select {
				case <-r.Context().Done():
					close(requestStopped)
				case <-release:
					w.Header().Set("Content-Type", "application/json")
					_, _ = w.Write([]byte(`{"message":{"content":"late plan"}}`))
				}
			})
			t.Cleanup(func() { close(release) })
			require.NoError(t, app.presets.SetSetting("llm_generate_model", "test-text-planner"))
			app.queueSvc.Handle(queue.JobStylistFrame, func(*generation.Service, *queue.Job) (*queue.JobResult, error) {
				return &queue.JobResult{}, nil
			})
			id, err := app.EnqueueStylistPlanning(planningQueueRequest(StylistPlanningModePlan))
			require.NoError(t, err)
			app.queueSvc.Start(context.Background())
			t.Cleanup(func() { app.queueSvc.Stop(planningQueueTestWait) })
			select {
			case <-entered:
			case <-time.After(planningQueueTestWait):
				t.Fatal("queued native planning request did not start")
			}
			if stop == "cancel" {
				require.NoError(t, app.queueSvc.CancelJob(id))
			} else {
				app.queueSvc.Stop(planningQueueTestWait)
			}
			select {
			case <-requestStopped:
			case <-time.After(planningQueueTestWait):
				t.Fatal("queue stop left the planner HTTP request running")
			}
			job, err := store.Get(id)
			require.NoError(t, err)
			require.NotNil(t, job)
			assert.Empty(t, job.Result, "no partial or late proposal may survive cancellation")
			if stop == "shutdown" {
				assert.Equal(t, queue.StatusPending, job.Status, "interrupted planning is resumable after app shutdown")
				assert.Zero(t, job.RetryCount)
				assert.NotEmpty(t, job.Params, "shutdown keeps the planning request for restart")
			} else {
				assert.NotEqual(t, queue.StatusCompleted, job.Status)
				assert.NotEqual(t, queue.StatusRunning, job.Status)
				// A following photo must be able to claim the same worker after planning cancellation.
				frame, err := app.queueSvc.Enqueue(queue.JobStylistFrame, map[string]any{"shot": "after planning cancellation"}, "stylist")
				require.NoError(t, err)
				require.Eventually(t, func() bool {
					next, err := store.Get(frame)
					return err == nil && next != nil && next.Status == queue.StatusCompleted
				}, planningQueueTestWait, time.Millisecond)
			}
		})
	}
}

func planningQueueRequest(mode string) StylistPlanningRequest {
	plan := stylist.PlanRequest{Person: "Anna", Frames: 1, Locale: "en", Seed: 1, Wish: "night portrait"}
	return StylistPlanningRequest{Mode: mode, Plan: plan, Suggest: stylist.SuggestRequest{Plan: plan}, Index: 0}
}

func TestStylistPlanningSubmissionPersistsBehindPhotoshootWithoutCallingModels(t *testing.T) {
	for _, mode := range []string{StylistPlanningModePlan, StylistPlanningModeSuggest, StylistPlanningModeRegenerate} {
		t.Run(mode, func(t *testing.T) {
			app, store, requests := planningQueueApp(t)
			frame, err := store.Create(queue.JobStylistFrame, `{"shot":"already shooting"}`, "stylist")
			require.NoError(t, err)
			id, err := app.EnqueueStylistPlanning(planningQueueRequest(mode))
			require.NoError(t, err, "planning must be accepted while photo jobs are queued")
			require.Greater(t, id, frame)
			assert.Zero(t, requests.Load(), "submission must neither resolve/load LLM nor unload SD")
			job, err := store.Get(id)
			require.NoError(t, err)
			require.NotNil(t, job)
			assert.Equal(t, queue.JobStylistPlan, job.Type)
			assert.Equal(t, queue.StatusPending, job.Status)
			var saved StylistPlanningRequest
			require.NoError(t, json.Unmarshal([]byte(job.Params), &saved))
			assert.Equal(t, mode, saved.Mode)
			first, err := store.ClaimNext()
			require.NoError(t, err)
			require.NotNil(t, first)
			assert.Equal(t, frame, first.ID, "existing photoshoot keeps its place before planning")
			require.NoError(t, store.UpdateCompleted(frame, `{}`))
			next, err := store.ClaimNext()
			require.NoError(t, err)
			require.NotNil(t, next)
			assert.Equal(t, id, next.ID)
			assert.Zero(t, requests.Load())
		})
	}
}

func TestStylistPlanningPendingCancelLeavesPhotoshootIntact(t *testing.T) {
	app, store, requests := planningQueueApp(t)
	frame, err := store.Create(queue.JobStylistFrame, `{}`, "stylist")
	require.NoError(t, err)
	id, err := app.EnqueueStylistPlanning(planningQueueRequest(StylistPlanningModeSuggest))
	require.NoError(t, err)
	require.NoError(t, app.queueSvc.CancelJob(id))
	job, err := store.Get(id)
	require.NoError(t, err)
	assert.Equal(t, queue.StatusCancelled, job.Status)
	remaining, err := store.Get(frame)
	require.NoError(t, err)
	assert.Equal(t, queue.StatusPending, remaining.Status)
	assert.Zero(t, requests.Load())
}

func TestStylistPlanningLatestRestoresPersistedResultBeyondQueuePanel(t *testing.T) {
	app, store, _ := planningQueueApp(t)
	id, err := app.EnqueueStylistPlanning(planningQueueRequest(StylistPlanningModePlan))
	require.NoError(t, err)
	const result = `{"planning":{"mode":"plan","plan":{"series":[],"used_llm":false}}}`
	require.NoError(t, store.UpdateCompleted(id, result))
	const beyondPanel = 101
	for range beyondPanel {
		other, err := store.Create(queue.JobStylistFrame, `{}`, "stylist")
		require.NoError(t, err)
		require.NoError(t, store.UpdateCompleted(other, `{}`))
	}
	foreign, err := store.Create(queue.JobStylistPlan, `{"mode":"plan"}`, "unrelated_source")
	require.NoError(t, err)
	require.NoError(t, store.UpdateCompleted(foreign, `{}`))
	restored := &App{presets: app.presets, config: app.config, queueSvc: queue.NewService(store, nil, collectionTestEmitter{})}
	got, err := restored.GetLatestStylistPlanning()
	require.NoError(t, err)
	require.NotNil(t, got)
	assert.Equal(t, id, got.ID)
	assert.Equal(t, result, got.Result)
	assert.NotEmpty(t, got.Params, "the restored page needs the original form request")
	require.NoError(t, restored.ConsumeStylistPlanning(id))
	got, err = restored.GetLatestStylistPlanning()
	require.NoError(t, err)
	assert.Nil(t, got, "a consumed completed proposal must not reappear on reopen")
	untouched, err := store.Get(foreign)
	require.NoError(t, err)
	require.NotNil(t, untouched)
}

func TestStylistPlanningConsumeCannotDeleteActiveOrUnrelatedJobs(t *testing.T) {
	app, store, _ := planningQueueApp(t)
	active, err := app.EnqueueStylistPlanning(planningQueueRequest(StylistPlanningModePlan))
	require.NoError(t, err)
	foreign, err := store.Create(queue.JobStylistFrame, `{}`, "stylist")
	require.NoError(t, err)
	require.NoError(t, store.UpdateCompleted(foreign, `{}`))
	for _, id := range []int64{active, foreign} {
		_ = app.ConsumeStylistPlanning(id)
		kept, err := store.Get(id)
		require.NoError(t, err)
		require.NotNil(t, kept, "consumption may remove only a finished page planning result")
	}
}

func TestStylistPlanningUnconsumedResultSurvivesCompletedHistoryCleanup(t *testing.T) {
	app, store, _ := planningQueueApp(t)
	id, err := app.EnqueueStylistPlanning(planningQueueRequest(StylistPlanningModePlan))
	require.NoError(t, err)
	const result = `{"planning":{"mode":"plan","plan":{"series":[],"used_llm":false}}}`
	require.NoError(t, store.UpdateCompleted(id, result))
	photo, err := store.Create(queue.JobStylistFrame, `{}`, "stylist")
	require.NoError(t, err)
	require.NoError(t, store.UpdateCompleted(photo, `{}`))
	require.NoError(t, store.ClearCompleted())
	got, err := app.GetLatestStylistPlanning()
	require.NoError(t, err)
	require.NotNil(t, got, "clearing queue history must preserve a proposal the page has not consumed")
	assert.Equal(t, id, got.ID)
	assert.Equal(t, result, got.Result)
	deletedPhoto, err := store.Get(photo)
	require.NoError(t, err)
	assert.Nil(t, deletedPhoto, "ordinary completed image history still clears")
	require.NoError(t, app.ConsumeStylistPlanning(id))
	got, err = app.GetLatestStylistPlanning()
	require.NoError(t, err)
	assert.Nil(t, got)
}

func TestStylistPlanningManualPlanDoesNotResolveUnavailableLLM(t *testing.T) {
	for _, mode := range []string{StylistPlanningModePlan, StylistPlanningModeRegenerate} {
		t.Run(mode, func(t *testing.T) {
			app, store, requests := planningQueueApp(t)
			req := planningQueueRequest(mode)
			req.Plan.Aspects = map[string]stylist.AspectChoice{}
			for _, aspect := range []string{"outfit", "hair", "makeup", "background", "pose"} {
				req.Plan.Aspects[aspect] = stylist.AspectChoice{Mode: stylist.ModeKeep}
			}
			id, err := app.EnqueueStylistPlanning(req)
			require.NoError(t, err)
			app.queueSvc.Start(context.Background())
			t.Cleanup(func() { app.queueSvc.Stop(planningQueueTestWait) })
			var job *queue.Job
			require.Eventually(t, func() bool {
				job, err = store.Get(id)
				return err == nil && job != nil && job.Status != queue.StatusPending && job.Status != queue.StatusRunning
			}, planningQueueTestWait, time.Millisecond)
			require.Equal(t, queue.StatusCompleted, job.Status, job.Error)
			var envelope struct {
				Planning json.RawMessage `json:"planning"`
			}
			require.NoError(t, json.Unmarshal([]byte(job.Result), &envelope))
			assert.NotEmpty(t, envelope.Planning)
			assert.Zero(t, requests.Load(), "all manual choices must work without model listing, capacity probes or LLM calls")
		})
	}
}
