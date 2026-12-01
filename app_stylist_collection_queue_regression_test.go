package main

import (
	"context"
	"encoding/json"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/Zazza/imagecaster/internal/queue"
	"github.com/Zazza/imagecaster/internal/stylist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func queuedCollectionTestService(t *testing.T) (*App, *stylistCollectionService, *queue.Store, *atomic.Int32) {
	t.Helper()
	app, store, _ := planningQueueApp(t)
	var calls atomic.Int32
	suggest := func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		calls.Add(1)
		return collectionTestPlan("queued collection", req.Plan.Frames), nil
	}
	service := newStylistCollectionService(app.presets, app.queueSvc, suggest, collectionTestPrepare)
	service.queued = true
	app.collectionOnce.Do(func() { app.collection = service })
	app.queueSvc.Handle(queue.JobStylistPlan, func(gen *generation.Service, job *queue.Job) (*queue.JobResult, error) {
		var req StylistPlanningRequest
		if err := json.Unmarshal([]byte(job.Params), &req); err != nil {
			return nil, err
		}
		err := service.runQueued(gen.PlanningContext(), job.ID, req.CollectionRequestID, suggest)
		return &queue.JobResult{}, err
	})
	return app, service, store, &calls
}

func TestStylistCollectionPlanningWaitsForPhotoshootInCommonQueue(t *testing.T) {
	app, service, store, calls := queuedCollectionTestService(t)
	entered, release := make(chan struct{}), make(chan struct{})
	app.queueSvc.Handle(queue.JobStylistFrame, func(*generation.Service, *queue.Job) (*queue.JobResult, error) {
		close(entered)
		<-release
		return &queue.JobResult{}, nil
	})
	frame, err := store.Create(queue.JobStylistFrame, `{}`, "stylist")
	require.NoError(t, err)
	app.queueSvc.Start(context.Background())
	t.Cleanup(func() { app.queueSvc.Stop(planningQueueTestWait) })
	released := false
	t.Cleanup(func() {
		if !released {
			close(release)
		}
	})
	select {
	case <-entered:
	case <-time.After(planningQueueTestWait):
		t.Fatal("photoshoot did not start")
	}
	state, err := service.Start(collectionTestRequest(2, 1))
	require.NoError(t, err)
	require.Positive(t, state.PlanningJobID, "collection planning must persist its actual common queue job")
	planningID := state.PlanningJobID
	job, err := store.Get(planningID)
	require.NoError(t, err)
	require.NotNil(t, job)
	assert.Greater(t, job.ID, frame)
	assert.Equal(t, queue.JobStylistPlan, job.Type)
	assert.Equal(t, queue.StatusPending, job.Status)
	assert.Zero(t, calls.Load(), "the photoshoot still owns the worker and GPU")
	_, err = service.Start(collectionTestRequest(2, 1))
	require.NoError(t, err)
	var rows int
	require.NoError(t, app.presets.DB().QueryRow(`SELECT COUNT(*) FROM job_queue WHERE type = ?`, queue.JobStylistPlan).Scan(&rows))
	assert.Equal(t, 1, rows, "repeating Start while queued must reuse the persisted planning job")
	close(release)
	released = true
	ready := collectionWait(t, service, "ready")
	require.Len(t, ready.Items, 2)
	assert.EqualValues(t, 2, calls.Load())
	require.Eventually(t, func() bool {
		job, err = store.Get(planningID)
		return err == nil && job != nil && job.Status == queue.StatusCompleted
	}, planningQueueTestWait, time.Millisecond)
	restored := newStylistCollectionService(app.presets, app.queueSvc, func(stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		t.Error("restoring accepted collection results must not run planning again")
		return nil, nil
	}, collectionTestPrepare)
	restored.queued = true
	afterRestart, err := restored.Get()
	require.NoError(t, err)
	require.Equal(t, "ready", afterRestart.Status)
	assert.Equal(t, ready.Items, afterRestart.Items)
}

func TestStylistCollectionPauseCancelsPendingCommonQueuePlanning(t *testing.T) {
	app, service, store, calls := queuedCollectionTestService(t)
	state, err := service.Start(collectionTestRequest(2, 1))
	require.NoError(t, err)
	queuedID := state.PlanningJobID
	require.Positive(t, queuedID)
	paused, err := service.Pause()
	require.NoError(t, err)
	assert.Equal(t, "paused", paused.Status)
	job, err := store.Get(queuedID)
	require.NoError(t, err)
	require.NotNil(t, job)
	assert.Equal(t, queue.StatusCancelled, job.Status)
	assert.Zero(t, calls.Load())
	restored := newStylistCollectionService(app.presets, app.queueSvc, nil, collectionTestPrepare)
	restored.queued = true
	afterRestart, err := restored.Get()
	require.NoError(t, err)
	assert.Equal(t, "paused", afterRestart.Status)
	assert.Empty(t, afterRestart.Items)
}

func TestStylistCollectionRestartAfterAcceptedCheckpointDoesNotPlanTwice(t *testing.T) {
	app, service, store, calls := queuedCollectionTestService(t)
	state, err := service.Start(collectionTestRequest(2, 1))
	require.NoError(t, err)
	job, err := store.ClaimNext()
	require.NoError(t, err)
	require.NotNil(t, job)
	require.Equal(t, state.PlanningJobID, job.ID)
	var req StylistPlanningRequest
	require.NoError(t, json.Unmarshal([]byte(job.Params), &req))
	suggest := func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		calls.Add(1)
		return collectionTestPlan("accepted before crash", req.Plan.Frames), nil
	}
	require.NoError(t, service.runQueued(context.Background(), job.ID, req.CollectionRequestID, suggest))
	ready := collectionWait(t, service, "ready")
	require.EqualValues(t, 2, calls.Load())
	// The app stopped after saving the accepted plans, before marking the job completed.
	job, err = store.Get(job.ID)
	require.NoError(t, err)
	require.Equal(t, queue.StatusRunning, job.Status)
	restored := newStylistCollectionService(app.presets, app.queueSvc, suggest, collectionTestPrepare)
	restored.queued = true
	app.queueSvc.Handle(queue.JobStylistPlan, func(gen *generation.Service, job *queue.Job) (*queue.JobResult, error) {
		var req StylistPlanningRequest
		if err := json.Unmarshal([]byte(job.Params), &req); err != nil {
			return nil, err
		}
		err := restored.runQueued(gen.PlanningContext(), job.ID, req.CollectionRequestID, suggest)
		return &queue.JobResult{}, err
	})
	app.queueSvc.Start(context.Background())
	t.Cleanup(func() { app.queueSvc.Stop(planningQueueTestWait) })
	// Advance the existing crash retry delay without waiting for its wall clock.
	_, err = app.presets.DB().Exec(`UPDATE job_queue SET next_retry_at = NULL WHERE id = ?`, state.PlanningJobID)
	require.NoError(t, err)
	app.queueSvc.ResumeQueue()
	completed := assert.Eventually(t, func() bool {
		job, err = store.Get(state.PlanningJobID)
		return err == nil && job != nil && job.Status == queue.StatusCompleted
	}, planningQueueTestWait, time.Millisecond)
	require.True(t, completed, "persisted job after restart: %+v; error: %v", job, err)
	afterRestart, err := restored.Get()
	require.NoError(t, err)
	assert.Equal(t, ready.Items, afterRestart.Items)
	assert.EqualValues(t, 2, calls.Load(), "already accepted results survive replay of the persisted running job")
}

func TestStylistCollectionAppShutdownPreservesPendingPlanningForRestart(t *testing.T) {
	app, service, store, calls := queuedCollectionTestService(t)
	before, err := service.Start(collectionTestRequest(2, 1))
	require.NoError(t, err)
	require.Positive(t, before.PlanningJobID)
	app.shutdown(context.Background())
	job, err := store.Get(before.PlanningJobID)
	require.NoError(t, err)
	require.NotNil(t, job)
	assert.Equal(t, queue.StatusPending, job.Status, "closing the app must preserve queued collection work")
	assert.Zero(t, calls.Load())
	current, err := service.Get()
	require.NoError(t, err)
	assert.Equal(t, "planning", current.Status, "shutdown is not the user's Pause action")
	assert.Equal(t, before.PlanningJobID, current.PlanningJobID)
	restoredQueue := queue.NewService(store, nil, collectionTestEmitter{})
	restored := newStylistCollectionService(app.presets, restoredQueue, nil, collectionTestPrepare)
	restored.queued = true
	afterRestart, err := restored.Get()
	require.NoError(t, err)
	require.NotNil(t, afterRestart)
	assert.Equal(t, "planning", afterRestart.Status)
	assert.Equal(t, before.PlanningJobID, afterRestart.PlanningJobID, "restart reuses the pending job instead of duplicating it")
	var rows int
	require.NoError(t, app.presets.DB().QueryRow(`SELECT COUNT(*) FROM job_queue WHERE type = ?`, queue.JobStylistPlan).Scan(&rows))
	assert.Equal(t, 1, rows)
}
