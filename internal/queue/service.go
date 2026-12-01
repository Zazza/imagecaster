package queue

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/Zazza/imagecaster/internal/sd"
)

type Service struct {
	store       *Store
	worker      *Worker
	emit        EventEmitter
	interruptFn func()
	cancel      context.CancelFunc
	cleanup     func(jobID int64)
}

func NewService(store *Store, processor Processor, emit EventEmitter) *Service {
	worker := NewWorker(store, processor, emit)
	return &Service{
		store:  store,
		worker: worker,
		emit:   emit,
	}
}

func (s *Service) Start(ctx context.Context) {
	ctx, s.cancel = context.WithCancel(ctx)
	if err := s.store.ResetRunningToPending(); err != nil {
		log.Printf("[queue] reset running jobs: %v", err)
	}
	s.worker.Start(ctx)
	s.worker.Notify()
}

func (s *Service) Stop(timeout time.Duration) {
	if s.cancel == nil {
		return
	}
	s.cancel()
	select {
	case <-s.worker.Done():
	case <-time.After(timeout):
		log.Printf("[queue] stop: worker did not finish in %s", timeout)
	}
}

func (s *Service) SetJobCleanup(fn func(jobID int64)) {
	s.cleanup = fn
	s.worker.SetCleanup(fn)
}

func (s *Service) Handle(t JobType, h Handler) {
	if r, ok := s.worker.processor.(handlerRegistry); ok {
		r.handle(t, h)
	}
}

func (s *Service) cleanupJob(id int64) {
	if f, ok := s.worker.processor.(forgetter); ok {
		f.Forget(id)
	}
	if s.cleanup != nil {
		s.cleanup(id)
	}
}

func (s *Service) Enqueue(jobType JobType, params any, source string) (int64, error) {
	if err := validateJobParams(jobType, params); err != nil {
		return 0, err
	}

	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return 0, fmt.Errorf("marshal params: %w", err)
	}

	id, err := s.store.Create(jobType, string(paramsJSON), source)
	if err != nil {
		return 0, err
	}

	s.worker.Notify()
	s.emit.Emit(EventQueueChanged)
	return id, nil
}

func (s *Service) EnqueueLabeled(jobType JobType, params any, source, label string) (int64, error) {
	if err := validateJobParams(jobType, params); err != nil {
		return 0, err
	}
	paramsJSON, err := json.Marshal(params)
	if err != nil {
		return 0, fmt.Errorf("marshal params: %w", err)
	}
	id, err := s.store.CreateLabeled(jobType, string(paramsJSON), source, label)
	if err != nil {
		return 0, err
	}
	s.worker.Notify()
	s.emit.Emit(EventQueueChanged)
	return id, nil
}

func (s *Service) RemoveJob(id int64) error {
	deleted, err := s.store.Delete(id)
	if err != nil {
		return err
	}
	if !deleted {
		return nil
	}
	s.cleanupJob(id)
	s.emit.Emit(EventQueueChanged)
	return nil
}

func (s *Service) RetryJob(id int64) error {
	ok, err := s.store.RetryFailed(id)
	if err != nil {
		return err
	}
	if !ok {
		return fmt.Errorf("job %d is not failed", id)
	}
	s.worker.Notify()
	s.emit.Emit(EventQueueChanged)
	return nil
}

func (s *Service) SetInterruptFn(fn func()) {
	s.interruptFn = fn
}

func (s *Service) CancelJob(id int64) error {
	job, err := s.store.Get(id)
	if err != nil || job == nil {
		return fmt.Errorf("job not found")
	}

	if job.Status == StatusRunning || job.Status == StatusPending || (job.Status == StatusPaused && job.Type == JobStylistPlan) {
		s.worker.mu.Lock()
		if s.worker.current != nil && s.worker.current.ID == id && s.worker.cancelFn != nil {
			s.worker.cancelFn(sd.ErrUserCancel)
		}
		err := s.store.CancelActive(id)
		s.worker.mu.Unlock()
		if err != nil {
			return err
		}
		if job.Status == StatusPending || job.Status == StatusPaused {
			s.cleanupJob(id)
		}
		s.emit.Emit(EventQueueChanged)
		return nil
	}

	return fmt.Errorf("cannot cancel job with status %s", job.Status)
}

func (s *Service) PauseQueue() {
	s.worker.Pause()
}

func (s *Service) ResumeQueue() {
	s.worker.Resume()
}

func (s *Service) IsPaused() bool {
	return s.worker.IsPaused()
}

func (s *Service) CancelQueue() error {
	if s.interruptFn != nil {
		s.interruptFn()
	}
	s.worker.CancelCurrent()
	if cur := s.worker.CurrentJob(); cur != nil {
		if err := s.store.UpdateStatus(cur.ID, StatusFailed, "cancelled by user"); err != nil {
			log.Printf("[queue] job %d: mark cancelled: %v", cur.ID, err)
		}
	}
	if err := s.store.CancelPending(); err != nil {
		return err
	}
	s.emit.Emit(EventQueueChanged)
	return nil
}

const panelFinishedLimit = 100

func (s *Service) GetQueue() ([]*Job, error) {
	return s.store.ListForPanel(panelFinishedLimit)
}

func (s *Service) Results(ids []int64) ([]*Job, error) {
	return s.store.Results(ids)
}

func (s *Service) ActiveCount() (int, error) {
	return s.store.ActiveCount()
}

func (s *Service) ClearCompleted() error {
	if err := s.store.ClearCompleted(); err != nil {
		return err
	}
	s.emit.Emit(EventQueueChanged)
	return nil
}

func (s *Service) ResumePausedJobs() (int, error) {
	count, err := s.store.ResumePausedJobs()
	if err != nil {
		return 0, err
	}
	if count > 0 {
		s.worker.Notify()
		s.emit.Emit(EventQueueChanged)
	}
	return count, nil
}

func (s *Service) HasPausedJobs() (bool, error) {
	return s.store.HasPausedJobs()
}

func (s *Service) LatestPlanning(source string) (*Job, error) { return s.store.LatestPlanning(source) }
func (s *Service) PlanningJob(id int64) (*Job, error)         { return s.store.Get(id) }
func (s *Service) ConsumePlanning(id int64, source string) error {
	if err := s.store.ConsumePlanning(id, source); err != nil {
		return err
	}
	s.cleanupJob(id)
	s.emit.Emit(EventQueueChanged)
	return nil
}
