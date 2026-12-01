package main

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"strconv"
	"strings"
	"sync"

	"github.com/Zazza/imagecaster/internal/queue"
	"github.com/Zazza/imagecaster/internal/stylist"
)

const (
	stylistCollectionKey          = "stylist_collection_draft"
	stylistCollectionMaxShoots    = 100
	stylistCollectionConceptLimit = 8
	stylistCollectionConceptRunes = 160
	stylistCollectionRequestIDMax = 128
	stylistCollectionMaxBytes     = 16 << 20
	collectionPlanning            = "planning"
	collectionPaused              = "paused"
	collectionFailed              = "failed"
	collectionReady               = "ready"
	collectionLaunched            = "launched"
)

type StylistCollectionRequest struct {
	RequestID string                 `json:"request_id"`
	Count     int                    `json:"count"`
	Suggest   stylist.SuggestRequest `json:"suggest"`
	Shoot     StylistShootRequest    `json:"shoot"`
	SessionID int64                  `json:"session_id,omitempty"`
}

type StylistCollectionItem struct {
	ID     int                   `json:"id"`
	Plan   stylist.SuggestResult `json:"plan"`
	JobIDs []int64               `json:"job_ids,omitempty"`
}

type StylistCollection struct {
	PlanningJobID int64                    `json:"planning_job_id,omitempty"`
	Revision      int64                    `json:"revision"`
	Status        string                   `json:"status"`
	Count         int                      `json:"count"`
	Request       StylistCollectionRequest `json:"request"`
	Items         []StylistCollectionItem  `json:"items"`
	Error         string                   `json:"error"`
	LaunchIDs     []int64                  `json:"launch_ids,omitempty"`
	PendingItemID int                      `json:"pending_item_id,omitempty"`
}

type stylistCollectionBatchQueue interface {
	EnqueueBatchWithCheckpoint([]queue.BatchItem, string, string, func([]int64) (string, error)) ([]int64, error)
}

type stylistCollectionService struct {
	queued  bool
	mu      sync.Mutex
	callMu  sync.Mutex
	store   stylistSettings
	queue   stylistCollectionBatchQueue
	suggest func(stylist.SuggestRequest) (*stylist.SuggestResult, error)
	prepare func(StylistShootRequest) ([]queue.BatchItem, error)
	state   *StylistCollection
	raw     string
	loaded  bool
	epoch   uint64
}

func newStylistCollectionService(st stylistSettings, q stylistCollectionBatchQueue, suggest func(stylist.SuggestRequest) (*stylist.SuggestResult, error), prepare func(StylistShootRequest) ([]queue.BatchItem, error)) *stylistCollectionService {
	return &stylistCollectionService{store: st, queue: q, suggest: suggest, prepare: prepare}
}

func cloneCollection[T any](v T) T {
	raw, _ := json.Marshal(v)
	var out T
	_ = json.Unmarshal(raw, &out)
	return out
}

func (s *stylistCollectionService) loadLocked() error {
	if s.loaded {
		return nil
	}
	raw, err := s.store.GetSetting(stylistCollectionKey)
	if err != nil {
		return err
	}
	if raw != "" {
		var state StylistCollection
		if err := json.Unmarshal([]byte(raw), &state); err != nil {
			return fmt.Errorf("сохранённые съёмки: %w", err)
		}
		if state.Status == collectionPlanning && state.PlanningJobID == 0 {
			state.Status = collectionPaused
			state.Revision++
		}
		s.state = &state
	}
	s.raw, s.loaded = raw, true
	return nil
}

func collectionJSON(state *StylistCollection) (string, error) {
	raw, err := json.Marshal(state)
	if err != nil {
		return "", err
	}
	if len(raw) > stylistCollectionMaxBytes {
		return "", errors.New("коллекция планов слишком большая")
	}
	return string(raw), nil
}

func (s *stylistCollectionService) saveLocked(state *StylistCollection) error {
	raw, err := collectionJSON(state)
	if err != nil {
		return err
	}
	if err := s.store.SetSetting(stylistCollectionKey, raw); err != nil {
		return err
	}
	s.state, s.raw = state, raw
	return nil
}

func (s *stylistCollectionService) Get() (*StylistCollection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return nil, err
	}
	if err := s.reconcilePlanningLocked(); err != nil {
		return nil, err
	}
	return cloneCollection(s.state), nil
}

func (s *stylistCollectionService) Clear() error {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return err
	}
	if s.state != nil && s.state.Status == collectionPlanning {
		return errors.New("сначала остановите подготовку съёмок")
	}
	if err := s.store.SetSetting(stylistCollectionKey, ""); err != nil {
		return err
	}
	s.epoch++
	s.state, s.raw = nil, ""
	return nil
}

func (s *stylistCollectionService) Start(req StylistCollectionRequest) (*StylistCollection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return nil, err
	}
	if s.state != nil && req.RequestID != "" && req.RequestID == s.state.Request.RequestID {
		return cloneCollection(s.state), nil
	}
	if s.state != nil && s.state.Status == collectionPlanning {
		return nil, errors.New("подготовка съёмок уже выполняется")
	}
	if strings.TrimSpace(req.RequestID) == "" || len(req.RequestID) > stylistCollectionRequestIDMax {
		return nil, errors.New("не задан идентификатор запроса съёмок")
	}
	if req.Count < 1 || req.Count > stylistCollectionMaxShoots {
		return nil, fmt.Errorf("съёмок от 1 до %d", stylistCollectionMaxShoots)
	}
	if err := stylist.CheckFrames(req.Suggest.Plan.Frames); err != nil {
		return nil, err
	}
	if s.suggest == nil {
		return nil, errors.New("планировщик недоступен")
	}
	if strings.TrimSpace(req.Shoot.Person) == "" {
		req.Shoot.Person = req.Suggest.Plan.Person
	}
	if strings.TrimSpace(req.Shoot.Person) == "" {
		return nil, errors.New("не выбран человек")
	}
	req = cloneCollection(req)
	req.Shoot.Series = nil
	req.Suggest.PreviousConcepts = nil
	revision := int64(1)
	if s.state != nil {
		revision = s.state.Revision + 1
	}
	next := &StylistCollection{Revision: revision, Status: collectionPlanning, Count: req.Count, Request: req, Items: []StylistCollectionItem{}}
	if err := s.scheduleLocked(next); err != nil {
		return nil, err
	}
	return cloneCollection(s.state), nil
}

func (s *stylistCollectionService) Pause() (*StylistCollection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return nil, err
	}
	if s.state == nil {
		return nil, nil
	}
	if s.state.Status != collectionPlanning {
		return cloneCollection(s.state), nil
	}
	next := cloneCollection(s.state)
	next.Status = collectionPaused
	next.Revision++
	if err := s.saveLocked(next); err != nil {
		return nil, err
	}
	s.epoch++
	if s.queued && next.PlanningJobID != 0 {
		if control, ok := s.queue.(interface{ CancelJob(int64) error }); ok {
			if err := control.CancelJob(next.PlanningJobID); err != nil {
				return cloneCollection(s.state), err
			}
		}
	}
	return cloneCollection(s.state), nil
}

func (s *stylistCollectionService) Resume() (*StylistCollection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return nil, err
	}
	if err := s.reconcilePlanningLocked(); err != nil {
		return nil, err
	}
	if s.state == nil {
		return nil, errors.New("нет сохранённых съёмок")
	}
	if s.state.Status == collectionPlanning || s.state.Status == collectionReady || s.state.Status == collectionLaunched {
		return cloneCollection(s.state), nil
	}
	if s.suggest == nil {
		return nil, errors.New("планировщик недоступен")
	}
	next := cloneCollection(s.state)
	next.Status = collectionPlanning
	next.Error = ""
	next.Revision++
	if err := s.scheduleLocked(next); err != nil {
		return nil, err
	}
	return cloneCollection(s.state), nil
}

func collectionPlanValid(plan stylist.SuggestResult, frames int) error {
	if strings.TrimSpace(plan.Target) == "" {
		return errors.New("в плане не выбрана модель или стиль")
	}
	count := 0
	for _, series := range plan.Series {
		for _, shot := range series.Shots {
			count++
			if strings.TrimSpace(shot.Prompt) == "" {
				return errors.New("в плане есть кадр без описания")
			}
		}
	}
	if err := stylist.CheckFrames(count); err != nil {
		return err
	}
	if frames > 0 && count != frames {
		return fmt.Errorf("в плане %d кадров вместо %d", count, frames)
	}
	_, err := collectionShoot(StylistShootRequest{}, plan)
	return err
}

func collectionPrevious(items []StylistCollectionItem, except int) []string {
	var out []string
	for _, item := range items {
		if item.ID != except {
			text := strings.TrimSpace(item.Plan.Concept)
			if text != "" {
				out = append(out, clipRunes(text, stylistCollectionConceptRunes))
			}
		}
	}
	if len(out) > stylistCollectionConceptLimit {
		out = out[len(out)-stylistCollectionConceptLimit:]
	}
	return out
}

func (s *stylistCollectionService) plan(epoch uint64) {
	s.planWith(epoch, context.Background(), s.suggest, 0)
}
func (s *stylistCollectionService) planWith(epoch uint64, ctx context.Context, suggest func(stylist.SuggestRequest) (*stylist.SuggestResult, error), jobID int64) {

	for {
		if ctx.Err() != nil {
			return
		}
		s.callMu.Lock()
		s.mu.Lock()
		if epoch != s.epoch || s.state == nil || s.state.Status != collectionPlanning || (jobID != 0 && s.state.PlanningJobID != jobID) {
			s.mu.Unlock()
			s.callMu.Unlock()
			return
		}
		req := cloneCollection(s.state.Request.Suggest)
		pending := s.state.PendingItemID
		if pending != 0 {
			for _, item := range s.state.Items {
				if item.ID == pending {
					req.Plan.Frames = 0
					for _, series := range item.Plan.Series {
						req.Plan.Frames += len(series.Shots)
					}
					break
				}
			}
		}
		req.PreviousConcepts = collectionPrevious(s.state.Items, pending)
		s.mu.Unlock()
		result, err := suggest(req)
		s.callMu.Unlock()
		if ctx.Err() != nil {
			return
		}
		if err == nil {
			if result == nil {
				err = errors.New("планировщик не вернул план")
			} else {
				err = collectionPlanValid(*result, req.Plan.Frames)
			}
		}
		s.mu.Lock()
		if epoch != s.epoch || s.state.Status != collectionPlanning {
			s.mu.Unlock()
			return
		}
		next := cloneCollection(s.state)
		next.Revision++
		if err != nil {
			next.Status = collectionFailed
			next.Error = err.Error()
		} else if pending != 0 {
			for i := range next.Items {
				if next.Items[i].ID == pending {
					next.Items[i].Plan = *result
					next.PendingItemID = 0
					break
				}
			}
		} else {
			id := 1
			for _, item := range next.Items {
				id = max(id, item.ID+1)
			}
			next.Items = append(next.Items, StylistCollectionItem{ID: id, Plan: *result})
		}
		if err == nil && len(next.Items) >= next.Count && next.PendingItemID == 0 {
			next.Status = collectionReady
		}
		if saveErr := s.saveLocked(next); saveErr != nil {
			s.state.Status = collectionFailed
			s.state.Error = "Не удалось сохранить планы: " + saveErr.Error()
			s.state.Revision++
			s.mu.Unlock()
			return
		}
		finished := next.Status != collectionPlanning
		s.mu.Unlock()
		if finished {
			return
		}
	}
}

func (s *stylistCollectionService) editableLocked(revision int64) error {
	if err := s.loadLocked(); err != nil {
		return err
	}
	if s.state == nil {
		return errors.New("нет сохранённых съёмок")
	}
	if s.state.Revision != revision {
		return queue.ErrCheckpointChanged
	}
	if s.state.Status == collectionPlanning || s.state.Status == collectionLaunched {
		return errors.New("сейчас нельзя изменить эту коллекцию")
	}
	return nil
}

func (s *stylistCollectionService) UpdateItem(id int, revision int64, plan stylist.SuggestResult) (*StylistCollection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.editableLocked(revision); err != nil {
		return nil, err
	}
	if err := collectionPlanValid(plan, 0); err != nil {
		return nil, err
	}
	next := cloneCollection(s.state)
	for i := range next.Items {
		if next.Items[i].ID == id {
			next.Items[i].Plan = cloneCollection(plan)
			if next.PendingItemID == id {
				next.PendingItemID = 0
				if len(next.Items) == next.Count {
					next.Status = collectionReady
					next.Error = ""
				}
			}
			next.Revision++
			if err := s.saveLocked(next); err != nil {
				return nil, err
			}
			return cloneCollection(s.state), nil
		}
	}
	return nil, errors.New("съёмка не найдена")
}

func (s *stylistCollectionService) DeleteItem(id int, revision int64) (*StylistCollection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.editableLocked(revision); err != nil {
		return nil, err
	}
	next := cloneCollection(s.state)
	for i := range next.Items {
		if next.Items[i].ID == id {
			next.Items = append(next.Items[:i], next.Items[i+1:]...)
			next.Count--
			next.Revision++
			if next.PendingItemID == id {
				next.PendingItemID = 0
			}
			if len(next.Items) == next.Count {
				next.Status = collectionReady
				next.Error = ""
			}
			if err := s.saveLocked(next); err != nil {
				return nil, err
			}
			return cloneCollection(s.state), nil
		}
	}
	return nil, errors.New("съёмка не найдена")
}

func (s *stylistCollectionService) RegenerateItem(id int, revision int64) (*StylistCollection, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.editableLocked(revision); err != nil {
		return nil, err
	}
	if s.suggest == nil {
		return nil, errors.New("планировщик недоступен")
	}
	next := cloneCollection(s.state)
	for _, item := range next.Items {
		if item.ID == id {
			next.PendingItemID = id
			next.Status = collectionPlanning
			next.Error = ""
			next.Revision++
			if err := s.scheduleLocked(next); err != nil {
				return nil, err
			}
			return cloneCollection(s.state), nil
		}
	}
	return nil, errors.New("съёмка не найдена")
}

func collectionShoot(template StylistShootRequest, plan stylist.SuggestResult) (StylistShootRequest, error) {
	req := cloneCollection(template)
	req.Series = cloneCollection(plan.Series)
	req.Base = ""
	req.Preset = 0
	req.Pipeline = 0
	kind, key, ok := strings.Cut(plan.Target, ":")
	if !ok || strings.TrimSpace(key) == "" {
		return req, errors.New("неизвестная цель съёмки")
	}
	switch kind {
	case "base":
		req.Base = key
	case "preset", "pipe":
		id, err := strconv.ParseInt(key, 10, 64)
		if err != nil || id <= 0 {
			return req, errors.New("некорректная цель съёмки")
		}
		if kind == "preset" {
			req.Preset = id
		} else {
			req.Pipeline = id
			req.Overrides = nil
		}
	default:
		return req, errors.New("неизвестная цель съёмки")
	}
	return req, nil
}

func (s *stylistCollectionService) Launch(revision int64) ([]int64, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	if err := s.loadLocked(); err != nil {
		return nil, err
	}
	if s.state != nil && s.state.Status == collectionLaunched {
		return append([]int64(nil), s.state.LaunchIDs...), nil
	}
	if err := s.editableLocked(revision); err != nil {
		return nil, err
	}
	if s.state.Status != collectionReady || len(s.state.Items) == 0 || len(s.state.Items) != s.state.Count {
		return nil, errors.New("сначала завершите подготовку съёмок")
	}
	if s.prepare == nil || s.queue == nil {
		return nil, errors.New("очередь съёмок недоступна")
	}
	var batch []queue.BatchItem
	var lengths []int
	for _, item := range s.state.Items {
		if err := collectionPlanValid(item.Plan, 0); err != nil {
			return nil, err
		}
		req, err := collectionShoot(s.state.Request.Shoot, item.Plan)
		if err != nil {
			return nil, err
		}
		items, err := s.prepare(req)
		if err != nil {
			return nil, fmt.Errorf("съёмка %d: %w", item.ID, err)
		}
		if len(items) == 0 {
			return nil, errors.New("в съёмке нет кадров")
		}
		for i := range items {
			items[i].SessionID = s.state.Request.SessionID
		}
		lengths = append(lengths, len(items))
		batch = append(batch, items...)
	}
	next := cloneCollection(s.state)
	next.Status = collectionLaunched
	next.Error = ""
	next.Revision++
	var raw string
	ids, err := s.queue.EnqueueBatchWithCheckpoint(batch, stylistCollectionKey, s.raw, func(ids []int64) (string, error) {
		next.LaunchIDs = append([]int64(nil), ids...)
		offset := 0
		for i, n := range lengths {
			next.Items[i].JobIDs = append([]int64(nil), ids[offset:offset+n]...)
			offset += n
		}
		var err error
		raw, err = collectionJSON(next)
		return raw, err
	})
	if err != nil {
		return nil, err
	}
	s.state, s.raw = next, raw
	return ids, nil
}

func (s *stylistCollectionService) scheduleLocked(next *StylistCollection) error {
	if !s.queued {
		if err := s.saveLocked(next); err != nil {
			return err
		}
		s.epoch++
		go s.plan(s.epoch)
		return nil
	}
	req := StylistPlanningRequest{Mode: stylistPlanningModeCollection, CollectionRequestID: next.Request.RequestID}
	var raw string
	_, err := s.queue.EnqueueBatchWithCheckpoint([]queue.BatchItem{{Type: queue.JobStylistPlan, Params: req, Source: stylistCollectionPlanningSource, Label: "Стилист: подготовка съёмок"}}, stylistCollectionKey, s.raw, func(ids []int64) (string, error) {
		next.PlanningJobID = ids[0]
		var err error
		raw, err = collectionJSON(next)
		return raw, err
	})
	if err != nil {
		return err
	}
	s.state, s.raw = next, raw
	s.epoch++
	return nil
}

func (s *stylistCollectionService) runQueued(ctx context.Context, jobID int64, requestID string, suggest func(stylist.SuggestRequest) (*stylist.SuggestResult, error)) error {
	s.mu.Lock()
	if err := s.loadLocked(); err != nil {
		s.mu.Unlock()
		return err
	}
	if s.state == nil || s.state.PlanningJobID != jobID || s.state.Request.RequestID != requestID {
		s.mu.Unlock()
		return errors.New("подготовка коллекции остановлена или заменена")
	}
	if s.state.Status == collectionReady || s.state.Status == collectionLaunched {
		s.mu.Unlock()
		return nil
	}
	if s.state.Status != collectionPlanning {
		s.mu.Unlock()
		return errors.New("подготовка коллекции остановлена")
	}
	epoch := s.epoch
	s.mu.Unlock()
	s.planWith(epoch, ctx, suggest, jobID)
	if err := ctx.Err(); err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	if s.state == nil || s.state.PlanningJobID != jobID || s.state.Status == collectionPaused {
		return errors.New("подготовка коллекции остановлена")
	}
	if s.state.Status == collectionFailed {
		return errors.New(s.state.Error)
	}
	return nil
}

func (s *stylistCollectionService) reconcilePlanningLocked() error {
	if !s.queued || s.state == nil || s.state.Status != collectionPlanning || s.state.PlanningJobID == 0 {
		return nil
	}
	jobs, ok := s.queue.(interface {
		PlanningJob(int64) (*queue.Job, error)
	})
	if !ok {
		return errors.New("проверка очереди планировщика недоступна")
	}
	job, err := jobs.PlanningJob(s.state.PlanningJobID)
	if err != nil {
		return err
	}
	if job != nil && (job.Status == queue.StatusPending || job.Status == queue.StatusRunning) {
		return nil
	}
	next := cloneCollection(s.state)
	next.Status = collectionPaused
	next.Revision++
	if job != nil && job.Status == queue.StatusFailed {
		next.Status = collectionFailed
		next.Error = job.Error
	}
	return s.saveLocked(next)
}
