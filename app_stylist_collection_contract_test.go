package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"path/filepath"
	"strings"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/preset"
	"github.com/Zazza/imagecaster/internal/queue"
	"github.com/Zazza/imagecaster/internal/stylist"
	"github.com/stretchr/testify/require"
)

const collectionTestTimeout = 5 * time.Second
const collectionLateReplyObservation = 40 * time.Millisecond

type collectionTestEmitter struct{}

func (collectionTestEmitter) Emit(string, ...any) {}

func collectionTestRequest(count, frames int) StylistCollectionRequest {
	return StylistCollectionRequest{RequestID: "test-collection", Count: count, Suggest: stylist.SuggestRequest{Plan: stylist.PlanRequest{Person: "Anna", Frames: frames, Locale: "ru", Wish: "Ночные портреты"}}, Shoot: StylistShootRequest{Person: "Anna", FaceSwap: true, FacePass: true, Size: "portrait"}}
}

func collectionTestPlan(concept string, frames int) *stylist.SuggestResult {
	result := &stylist.SuggestResult{Concept: concept, Light: "side light", Focus: "portrait", Target: "base:SDXL"}
	for _, size := range stylist.SeriesSizes(frames) {
		series := stylist.Series{Outfit: "black jacket", Hair: "bun", Makeup: "neutral", Background: "street", Place: "urban", Direction: "side light"}
		for range size {
			series.Shots = append(series.Shots, stylist.Shot{Pose: "standing", Prompt: concept + " full shot", Framing: "full"})
		}
		result.Series = append(result.Series, series)
	}
	return result
}

func collectionTestPrepare(req StylistShootRequest) ([]queue.BatchItem, error) {
	var items []queue.BatchItem
	for _, series := range req.Series {
		for _, shot := range series.Shots {
			items = append(items, queue.BatchItem{Type: queue.JobStylistFrame, Params: map[string]any{"person": req.Person, "shot": shot.Prompt, "face_swap": req.FaceSwap, "size": req.Size}, Source: "stylist", Label: shot.Prompt})
		}
	}
	return items, nil
}

func collectionTestEnv(t *testing.T, suggest func(stylist.SuggestRequest) (*stylist.SuggestResult, error)) (*stylistCollectionService, *preset.DB, *queue.Store, *queue.Service) {
	t.Helper()
	db, err := preset.Open(filepath.Join(t.TempDir(), "collection.db"))
	require.NoError(t, err)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	store := queue.NewStore(db.DB())
	q := queue.NewService(store, nil, collectionTestEmitter{})
	return newStylistCollectionService(db, q, suggest, collectionTestPrepare), db, store, q
}

func collectionWait(t *testing.T, service *stylistCollectionService, status string) *StylistCollection {
	t.Helper()
	var state *StylistCollection
	require.Eventually(t, func() bool {
		var err error
		state, err = service.Get()
		return err == nil && state != nil && state.Status == status
	}, collectionTestTimeout, time.Millisecond)
	return state
}

func TestStylistCollectionFiftyDraftsThenOneAtomicLaunch(t *testing.T) {
	const shoots, frames = 50, 10
	var calls atomic.Int32
	service, db, store, q := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		n := calls.Add(1)
		return collectionTestPlan(fmt.Sprintf("concept-%d", n), req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(shoots, frames))
	require.NoError(t, err)
	state := collectionWait(t, service, "ready")
	require.Len(t, state.Items, shoots)
	require.EqualValues(t, shoots, calls.Load())
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Zero(t, count, "planning must never create image jobs")
	restored := newStylistCollectionService(db, q, func(stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		t.Error("restoring must not replan")
		return nil, errors.New("unexpected call")
	}, collectionTestPrepare)
	state, err = restored.Get()
	require.NoError(t, err)
	require.Len(t, state.Items, shoots)
	ids, err := restored.Launch(state.Revision)
	require.NoError(t, err)
	require.Len(t, ids, shoots*frames)
	launched := collectionWait(t, restored, "launched")
	require.Equal(t, ids, launched.LaunchIDs)
	count, err = store.ActiveCount()
	require.NoError(t, err)
	require.Equal(t, shoots*frames, count)
	secondRestart := newStylistCollectionService(db, q, nil, collectionTestPrepare)
	afterRestart, err := secondRestart.Get()
	require.NoError(t, err)
	require.Equal(t, ids, afterRestart.LaunchIDs)
	_, _ = secondRestart.Launch(afterRestart.Revision)
	count, err = store.ActiveCount()
	require.NoError(t, err)
	require.Equal(t, shoots*frames, count, "restart must not permit duplicate launch")
}

func TestStylistCollectionPreservesFullConstraintsAndBoundsDiversity(t *testing.T) {
	const shoots, frames = 50, 10
	const maxConcepts, maxConceptRunes = 8, 160
	var calls atomic.Int32
	var mu sync.Mutex
	var requests []stylist.SuggestRequest
	service, _, _, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		mu.Lock()
		requests = append(requests, req)
		mu.Unlock()
		return collectionTestPlan(fmt.Sprintf("shoot-%d: ", calls.Add(1))+strings.Repeat("я", maxConceptRunes*2), req.Plan.Frames), nil
	})
	req := collectionTestRequest(shoots, frames)
	req.Suggest.Plan.Wish = strings.Repeat("Сохранить длинное русское ограничение полностью. ", 20) + "УНИКАЛЬНЫЙ ХВОСТ"
	req.Suggest.Plan.Aspects = map[string]stylist.AspectChoice{"outfit": {Mode: stylist.ModeCustom, Text: "exact black wool jacket", TextRu: "точный чёрный шерстяной жакет"}}
	_, err := service.Start(req)
	require.NoError(t, err)
	collectionWait(t, service, "ready")
	mu.Lock()
	defer mu.Unlock()
	require.Len(t, requests, shoots)
	for i, sent := range requests {
		require.Equal(t, req.Suggest.Plan, sent.Plan, "request %d must retain every user constraint", i)
		require.Equal(t, req.Suggest.Target, sent.Target)
		require.LessOrEqual(t, len(sent.PreviousConcepts), maxConcepts)
		for _, concept := range sent.PreviousConcepts {
			require.LessOrEqual(t, len([]rune(concept)), maxConceptRunes)
			require.NotContains(t, concept, "full shot")
		}
		if i > 0 {
			require.NotEmpty(t, sent.PreviousConcepts)
		}
	}
}

func TestStylistCollectionErrorResumeKeepsAcceptedPlans(t *testing.T) {
	const failedCall = 3
	var calls atomic.Int32
	service, _, store, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		n := calls.Add(1)
		if n == failedCall {
			return nil, errors.New("planner full context")
		}
		return collectionTestPlan(fmt.Sprintf("accepted-%d", n), req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(5, 2))
	require.NoError(t, err)
	failed := collectionWait(t, service, "failed")
	require.Len(t, failed.Items, failedCall-1)
	require.Contains(t, failed.Error, "planner full context")
	accepted, err := json.Marshal(failed.Items)
	require.NoError(t, err)
	_, err = service.Resume()
	require.NoError(t, err)
	ready := collectionWait(t, service, "ready")
	require.Len(t, ready.Items, 5)
	require.EqualValues(t, 6, calls.Load())
	retained, err := json.Marshal(ready.Items[:failedCall-1])
	require.NoError(t, err)
	require.JSONEq(t, string(accepted), string(retained))
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestStylistCollectionPauseDiscardsLatePlannerReplyAndCanRestore(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	finished := make(chan struct{})
	service, db, _, q := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		close(entered)
		<-release
		defer close(finished)
		return collectionTestPlan("stale answer", req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(2, 2))
	require.NoError(t, err)
	select {
	case <-entered:
	case <-time.After(collectionTestTimeout):
		t.Fatal("planner not started")
	}
	paused, err := service.Pause()
	require.NoError(t, err)
	require.Equal(t, "paused", paused.Status)
	close(release)
	select {
	case <-finished:
	case <-time.After(collectionTestTimeout):
		t.Fatal("planner did not return")
	}
	require.Never(t, func() bool {
		state, err := service.Get()
		return err != nil || state.Status != "paused" || len(state.Items) > 0
	}, collectionLateReplyObservation, time.Millisecond)
	restored := newStylistCollectionService(db, q, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		return collectionTestPlan("fresh answer", req.Plan.Frames), nil
	}, collectionTestPrepare)
	state, err := restored.Get()
	require.NoError(t, err)
	require.Empty(t, state.Items)
	_, err = restored.Resume()
	require.NoError(t, err)
	state = collectionWait(t, restored, "ready")
	require.Len(t, state.Items, 2)
	for _, item := range state.Items {
		require.Equal(t, "fresh answer", item.Plan.Concept)
	}
}

func TestStylistCollectionConcurrentStartAndLaunchDoNotDuplicate(t *testing.T) {
	var calls atomic.Int32
	service, _, store, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		return collectionTestPlan(fmt.Sprintf("concept-%d", calls.Add(1)), req.Plan.Frames), nil
	})
	const callers = 8
	var wg sync.WaitGroup
	for range callers {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = service.Start(collectionTestRequest(4, 2)) }()
	}
	wg.Wait()
	state := collectionWait(t, service, "ready")
	require.EqualValues(t, 4, calls.Load())
	for range callers {
		wg.Add(1)
		go func() { defer wg.Done(); _, _ = service.Launch(state.Revision) }()
	}
	wg.Wait()
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Equal(t, 8, count)
	collectionWait(t, service, "launched")
}

func TestStylistCollectionEditsDeletionAndRegenerationAffectOnlyChosenShoot(t *testing.T) {
	var calls atomic.Int32
	service, _, store, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		return collectionTestPlan(fmt.Sprintf("concept-%d", calls.Add(1)), req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(3, 2))
	require.NoError(t, err)
	state := collectionWait(t, service, "ready")
	firstID, secondID, thirdID := state.Items[0].ID, state.Items[1].ID, state.Items[2].ID
	state, err = service.UpdateItem(firstID, state.Revision, *collectionTestPlan("edited by user", 2))
	require.NoError(t, err)
	state, err = service.DeleteItem(secondID, state.Revision)
	require.NoError(t, err)
	_, err = service.RegenerateItem(thirdID, state.Revision)
	require.NoError(t, err)
	state = collectionWait(t, service, "ready")
	require.Len(t, state.Items, 2)
	require.Equal(t, "edited by user", state.Items[0].Plan.Concept)
	require.Equal(t, "concept-4", state.Items[1].Plan.Concept)
	ids, err := service.Launch(state.Revision)
	require.NoError(t, err)
	require.Len(t, ids, 4)
	for i, id := range ids {
		job, err := store.Get(id)
		require.NoError(t, err)
		require.Contains(t, job.Params, "Anna")
		require.Contains(t, job.Params, "portrait")
		if i < 2 {
			require.Contains(t, job.Params, "edited by user")
		} else {
			require.Contains(t, job.Params, "concept-4")
		}
		require.NotContains(t, job.Params, "concept-2")
	}
}

func TestStylistCollectionInvalidCountsRejectedBeforePlannerAndQueue(t *testing.T) {
	for _, counts := range [][2]int{{0, 1}, {-1, 1}, {101, 1}, {1, 0}, {1, 25}} {
		t.Run(fmt.Sprint(counts), func(t *testing.T) {
			var calls atomic.Int32
			service, _, store, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
				calls.Add(1)
				return collectionTestPlan("unexpected", req.Plan.Frames), nil
			})
			_, err := service.Start(collectionTestRequest(counts[0], counts[1]))
			require.Error(t, err)
			require.Zero(t, calls.Load())
			count, err := store.ActiveCount()
			require.NoError(t, err)
			require.Zero(t, count)
		})
	}
}

func TestStylistCollectionPlanningRPCRefusesRemoteLLM(t *testing.T) {
	app := &App{config: &config.Config{LLMUrl: "https://example.com"}}
	for _, action := range []struct {
		name string
		run  func() (*StylistCollection, error)
	}{
		{"start", func() (*StylistCollection, error) { return app.StylistCollectionStart(collectionTestRequest(2, 2)) }},
		{"resume", app.StylistCollectionResume},
		{"regenerate", func() (*StylistCollection, error) { return app.StylistCollectionRegenerateItem(1, 1) }},
	} {
		t.Run(action.name, func(t *testing.T) {
			state, err := action.run()
			require.ErrorContains(t, err, "локальным ИИ")
			require.Nil(t, state)
		})
	}
}

func TestStylistCollectionLaunchFailureKeepsDraftRetryableAfterRestart(t *testing.T) {
	service, db, store, q := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		return collectionTestPlan("retry draft", req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(2, 2))
	require.NoError(t, err)
	state := collectionWait(t, service, "ready")
	_, err = db.DB().Exec(`CREATE TRIGGER fail_collection_second_job BEFORE INSERT ON job_queue WHEN (SELECT COUNT(*) FROM job_queue) > 0 BEGIN SELECT RAISE(ABORT, 'injected second frame failure'); END`)
	require.NoError(t, err)
	ids, err := service.Launch(state.Revision)
	require.Error(t, err)
	require.Empty(t, ids)
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Zero(t, count)
	restored := newStylistCollectionService(db, q, nil, collectionTestPrepare)
	state, err = restored.Get()
	require.NoError(t, err)
	require.Len(t, state.Items, 2)
	require.Empty(t, state.LaunchIDs)
	require.NotEqual(t, "launched", state.Status)
	_, err = db.DB().Exec(`DROP TRIGGER fail_collection_second_job`)
	require.NoError(t, err)
	ids, err = restored.Launch(state.Revision)
	require.NoError(t, err)
	require.Len(t, ids, 4)
}

func TestStylistCollectionStaleEditorCannotOverwriteOrLaunch(t *testing.T) {
	service, _, store, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		return collectionTestPlan("original", req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(2, 2))
	require.NoError(t, err)
	before := collectionWait(t, service, "ready")
	updated, err := service.UpdateItem(before.Items[0].ID, before.Revision, *collectionTestPlan("latest edit", 2))
	require.NoError(t, err)
	_, err = service.UpdateItem(before.Items[0].ID, before.Revision, *collectionTestPlan("stale edit", 2))
	require.Error(t, err)
	_, err = service.DeleteItem(before.Items[1].ID, before.Revision)
	require.Error(t, err)
	_, err = service.Launch(before.Revision)
	require.Error(t, err)
	current, err := service.Get()
	require.NoError(t, err)
	require.Equal(t, updated, current)
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestStylistCollectionClearPersistsAndKeepsLaunchedQueue(t *testing.T) {
	for _, launch := range []bool{false, true} {
		t.Run(fmt.Sprintf("launched=%v", launch), func(t *testing.T) {
			service, db, store, q := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
				return collectionTestPlan("clear draft", req.Plan.Frames), nil
			})
			_, err := service.Start(collectionTestRequest(2, 2))
			require.NoError(t, err)
			state := collectionWait(t, service, "ready")
			if launch {
				_, err = service.Launch(state.Revision)
				require.NoError(t, err)
			}
			require.NoError(t, service.Clear())
			state, err = service.Get()
			require.NoError(t, err)
			require.Nil(t, state)
			restored := newStylistCollectionService(db, q, nil, collectionTestPrepare)
			state, err = restored.Get()
			require.NoError(t, err)
			require.Nil(t, state)
			count, err := store.ActiveCount()
			require.NoError(t, err)
			if launch {
				require.Equal(t, 4, count)
			} else {
				require.Zero(t, count)
			}
		})
	}
}

func TestStylistCollectionClearRejectsActivePlanning(t *testing.T) {
	entered, release := make(chan struct{}), make(chan struct{})
	service, _, _, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		close(entered)
		<-release
		return collectionTestPlan("active", req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(1, 1))
	require.NoError(t, err)
	select {
	case <-entered:
	case <-time.After(collectionTestTimeout):
		t.Fatal("planner not started")
	}
	err = service.Clear()
	close(release)
	require.Error(t, err)
	collectionWait(t, service, "ready")
}

func TestStylistCollectionRejectsPlannerReducingFrameCount(t *testing.T) {
	const requestedFrames = 10
	service, _, store, _ := collectionTestEnv(t, func(stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		return collectionTestPlan("silently shortened", 1), nil
	})
	_, err := service.Start(collectionTestRequest(2, requestedFrames))
	require.NoError(t, err)
	state := collectionWait(t, service, "failed")
	require.Empty(t, state.Items)
	require.NotEmpty(t, state.Error)
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Zero(t, count)
}

func TestStylistCollectionFailedRegenerationKeepsOriginalUntilResume(t *testing.T) {
	var calls atomic.Int32
	service, _, _, _ := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		n := calls.Add(1)
		if n == 3 {
			return nil, errors.New("regeneration planner unavailable")
		}
		return collectionTestPlan(fmt.Sprintf("concept-%d", n), req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(2, 2))
	require.NoError(t, err)
	state := collectionWait(t, service, "ready")
	before, err := json.Marshal(state.Items)
	require.NoError(t, err)
	_, err = service.RegenerateItem(state.Items[0].ID, state.Revision)
	require.NoError(t, err)
	state = collectionWait(t, service, "failed")
	retained, err := json.Marshal(state.Items)
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(retained))
	_, err = service.Resume()
	require.NoError(t, err)
	state = collectionWait(t, service, "ready")
	require.EqualValues(t, 4, calls.Load())
	require.Equal(t, "concept-4", state.Items[0].Plan.Concept)
	require.Equal(t, "concept-2", state.Items[1].Plan.Concept)
}

func TestStylistCollectionManualEditAfterFailedRegenerationSupersedesPendingRetry(t *testing.T) {
	var calls atomic.Int32
	service, db, _, q := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		n := calls.Add(1)
		if n == 3 {
			return nil, errors.New("regeneration planner unavailable")
		}
		return collectionTestPlan(fmt.Sprintf("concept-%d", n), req.Plan.Frames), nil
	})
	_, err := service.Start(collectionTestRequest(2, 2))
	require.NoError(t, err)
	state := collectionWait(t, service, "ready")
	selectedID := state.Items[0].ID
	_, err = service.RegenerateItem(selectedID, state.Revision)
	require.NoError(t, err)
	state = collectionWait(t, service, "failed")
	_, err = service.UpdateItem(selectedID, state.Revision, *collectionTestPlan("user resolved failed regeneration", 2))
	require.NoError(t, err)
	restored := newStylistCollectionService(db, q, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		calls.Add(1)
		return collectionTestPlan("must not replace manual correction", req.Plan.Frames), nil
	}, collectionTestPrepare)
	state, err = restored.Get()
	require.NoError(t, err)
	require.Equal(t, "ready", state.Status)
	_, _ = restored.Resume()
	state, err = restored.Get()
	require.NoError(t, err)
	require.EqualValues(t, 3, calls.Load())
	require.Equal(t, "user resolved failed regeneration", state.Items[0].Plan.Concept)
	require.Equal(t, "concept-2", state.Items[1].Plan.Concept)
}
