package queue

import (
	"database/sql"
	"encoding/json"
	"errors"
	"fmt"
	"strings"
)

var ErrCheckpointChanged = errors.New("план изменился; обновите его перед запуском")

type BatchItem struct {
	Type      JobType
	Params    any
	Source    string
	Label     string
	SessionID int64
}

type encodedBatchItem struct {
	BatchItem
	params string
	detail string
}

func (s *Service) EnqueueBatchWithCheckpoint(items []BatchItem, settingKey, expectedValue string, checkpoint func([]int64) (string, error)) ([]int64, error) {
	if len(items) == 0 || strings.TrimSpace(settingKey) == "" || checkpoint == nil {
		return nil, errors.New("нет кадров или сохранённого плана для запуска")
	}
	encoded := make([]encodedBatchItem, len(items))
	for i, item := range items {
		if err := validateJobParams(item.Type, item.Params); err != nil {
			return nil, fmt.Errorf("кадр %d: %w", i+1, err)
		}
		params, err := json.Marshal(item.Params)
		if err != nil {
			return nil, fmt.Errorf("кадр %d: %w", i+1, err)
		}
		detail, err := json.Marshal(map[string]string{"label": item.Label})
		if err != nil {
			return nil, err
		}
		encoded[i] = encodedBatchItem{BatchItem: item, params: string(params), detail: string(detail)}
	}
	ids, err := s.store.createBatchWithCheckpoint(encoded, settingKey, expectedValue, checkpoint)
	if err != nil {
		return nil, err
	}
	s.worker.Notify()
	s.emit.Emit(EventQueueChanged)
	return ids, nil
}

func (s *Store) createBatchWithCheckpoint(items []encodedBatchItem, key, expected string, checkpoint func([]int64) (string, error)) ([]int64, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}
	defer tx.Rollback()
	var current string
	if err := tx.QueryRow(`SELECT value FROM settings WHERE key = ?`, key).Scan(&current); err != nil && !errors.Is(err, sql.ErrNoRows) {
		return nil, err
	}
	if current != expected {
		return nil, ErrCheckpointChanged
	}
	ids := make([]int64, 0, len(items))
	for _, item := range items {
		result, err := tx.Exec(`INSERT INTO job_queue (type, status, params, source, progress_detail, session_id)
			VALUES (?, 'pending', ?, ?, ?, CASE WHEN EXISTS (SELECT 1 FROM sessions WHERE id = ?) THEN ? ELSE `+activeSessionSQL+` END)`,
			item.Type, item.params, item.Source, item.detail, item.SessionID, item.SessionID)
		if err != nil {
			return nil, err
		}
		id, err := result.LastInsertId()
		if err != nil {
			return nil, err
		}
		ids = append(ids, id)
	}
	value, err := checkpoint(ids)
	if err != nil {
		return nil, err
	}
	if _, err := tx.Exec(`INSERT INTO settings (key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, key, value); err != nil {
		return nil, err
	}
	if err := tx.Commit(); err != nil {
		return nil, err
	}
	return ids, nil
}
