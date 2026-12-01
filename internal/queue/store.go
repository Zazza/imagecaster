package queue

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"math"
	"strings"
	"time"
)

type Store struct {
	db *sql.DB
}

func NewStore(db *sql.DB) *Store {
	return &Store{db: db}
}

const jobColumns = `id, type, status, params, progress, progress_detail, result, error, source, created_at, started_at, completed_at, retry_count, max_retries, next_retry_at, session_id`

const panelColumns = `id, type, status, progress, progress_detail, error, source, created_at, started_at, completed_at, retry_count, max_retries, next_retry_at`

const activeSessionSQL = `(SELECT session_id FROM session_active WHERE id = 1)`
const collectionDraftSettingKey = "stylist_collection_draft"

const stripImageParams = `CASE WHEN json_valid(params) THEN json_remove(params, '$.image_base64', '$.mask_base64', '$.reference_image_base64', '$.garment_base64') ELSE params END`

func scanJob(scanner interface{ Scan(...any) error }, j *Job) error {
	var nextRetry sql.NullString
	var sessionID sql.NullInt64
	err := scanner.Scan(
		&j.ID, &j.Type, &j.Status, &j.Params, &j.Progress, &j.ProgressDetail,
		&j.Result, &j.Error, &j.Source, &j.CreatedAt, &j.StartedAt, &j.CompletedAt,
		&j.RetryCount, &j.MaxRetries, &nextRetry, &sessionID,
	)
	if err != nil {
		return err
	}
	if nextRetry.Valid {
		j.NextRetry = &nextRetry.String
	}
	j.SessionID = sessionID.Int64
	return nil
}

func scanPanelJob(scanner interface{ Scan(...any) error }, j *Job) error {
	var nextRetry sql.NullString
	err := scanner.Scan(
		&j.ID, &j.Type, &j.Status, &j.Progress, &j.ProgressDetail,
		&j.Error, &j.Source, &j.CreatedAt, &j.StartedAt, &j.CompletedAt,
		&j.RetryCount, &j.MaxRetries, &nextRetry,
	)
	if err != nil {
		return err
	}
	if nextRetry.Valid {
		j.NextRetry = &nextRetry.String
	}
	return nil
}

func (s *Store) Create(jobType JobType, params, source string) (int64, error) {
	result, err := s.db.Exec(
		`INSERT INTO job_queue (type, status, params, source, session_id) VALUES (?, 'pending', ?, ?, `+activeSessionSQL+`)`,
		jobType, params, source,
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) CreateLabeled(jobType JobType, params, source, label string) (int64, error) {
	detail, err := json.Marshal(map[string]string{"label": label})
	if err != nil {
		return 0, err
	}
	result, err := s.db.Exec(
		`INSERT INTO job_queue (type, status, params, source, progress_detail, session_id) VALUES (?, 'pending', ?, ?, ?, `+activeSessionSQL+`)`,
		jobType, params, source, string(detail),
	)
	if err != nil {
		return 0, err
	}
	return result.LastInsertId()
}

func (s *Store) ClaimNext() (*Job, error) {
	tx, err := s.db.Begin()
	if err != nil {
		return nil, err
	}

	var job Job
	err = scanJob(tx.QueryRow(
		fmt.Sprintf(`SELECT %s FROM job_queue
			WHERE status = 'pending' AND (next_retry_at IS NULL OR next_retry_at <= CURRENT_TIMESTAMP)
			ORDER BY (started_at IS NULL), created_at ASC, id ASC LIMIT 1`, jobColumns),
	), &job)

	if err == sql.ErrNoRows {
		tx.Rollback()
		return nil, nil
	}
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	_, err = tx.Exec(
		`UPDATE job_queue SET status = 'running', started_at = CURRENT_TIMESTAMP, next_retry_at = NULL WHERE id = ? AND status = 'pending'`,
		job.ID,
	)
	if err != nil {
		tx.Rollback()
		return nil, err
	}

	if err := tx.Commit(); err != nil {
		return nil, err
	}

	job.Status = StatusRunning
	return &job, nil
}

func (s *Store) UpdateStatus(id int64, status JobStatus, errMsg string) error {
	params := "params"
	if status == StatusCancelled {
		params = stripImageParams
	}
	if errMsg != "" {
		_, err := s.db.Exec(
			`UPDATE job_queue SET status = ?, error = ?, params = `+params+`, completed_at = CURRENT_TIMESTAMP WHERE id = ?`,
			status, errMsg, id,
		)
		return err
	}
	_, err := s.db.Exec(
		`UPDATE job_queue SET status = ?, params = `+params+`, completed_at = CURRENT_TIMESTAMP WHERE id = ?`,
		status, id,
	)
	return err
}

func (s *Store) UpdateCompleted(id int64, result string) error {
	_, err := s.db.Exec(
		`UPDATE job_queue SET status = 'completed', result = ?, params = `+stripImageParams+`, progress = 1, completed_at = CURRENT_TIMESTAMP WHERE id = ?`,
		result, id,
	)
	return err
}

func (s *Store) CancelActive(id int64) error {
	_, err := s.db.Exec(`UPDATE job_queue SET
		status = CASE WHEN status IN (?, ?) THEN ? ELSE ? END,
		error = CASE WHEN status IN (?, ?) THEN '' ELSE ? END,
		params = CASE WHEN status IN (?, ?) THEN `+stripImageParams+` ELSE params END,
		completed_at = CURRENT_TIMESTAMP
		WHERE id = ? AND (status IN (?, ?) OR (status = ? AND type = ?))`,
		StatusPending, StatusPaused, StatusCancelled, StatusFailed,
		StatusPending, StatusPaused, "cancelled by user", StatusPending, StatusPaused,
		id, StatusPending, StatusRunning, StatusPaused, JobStylistPlan)
	return err
}

func (s *Store) HasClaimable() (bool, error) {
	var ok bool
	err := s.db.QueryRow(
		`SELECT EXISTS (SELECT 1 FROM job_queue WHERE status = 'pending' AND (next_retry_at IS NULL OR next_retry_at <= CURRENT_TIMESTAMP))`,
	).Scan(&ok)
	return ok, err
}

func (s *Store) ActiveCount() (int, error) {
	var n int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM job_queue WHERE status IN ('pending', 'running')`).Scan(&n)
	return n, err
}

func (s *Store) ListForPanel(finishedLimit int) ([]*Job, error) {
	rows, err := s.db.Query(
		fmt.Sprintf(`SELECT %[1]s FROM job_queue WHERE status IN (?, ?, ?)
			UNION ALL
			SELECT %[1]s FROM (SELECT %[1]s FROM job_queue WHERE status NOT IN (?, ?, ?) ORDER BY created_at DESC, id DESC LIMIT ?)
			ORDER BY created_at DESC, id DESC`, panelColumns),
		StatusPending, StatusRunning, StatusPaused,
		StatusPending, StatusRunning, StatusPaused, finishedLimit,
	)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var jobs []*Job
	for rows.Next() {
		var j Job
		if err := scanPanelJob(rows, &j); err != nil {
			return nil, err
		}
		jobs = append(jobs, &j)
	}
	return jobs, rows.Err()
}

func (s *Store) Results(ids []int64) ([]*Job, error) {
	if len(ids) == 0 {
		return nil, nil
	}
	marks := strings.TrimSuffix(strings.Repeat("?,", len(ids)), ",")
	args := make([]any, len(ids))
	for i, id := range ids {
		args[i] = id
	}
	rows, err := s.db.Query(`SELECT id, type, status, result, error FROM job_queue WHERE id IN (`+marks+`)`, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var jobs []*Job
	for rows.Next() {
		var j Job
		if err := rows.Scan(&j.ID, &j.Type, &j.Status, &j.Result, &j.Error); err != nil {
			return nil, err
		}
		jobs = append(jobs, &j)
	}
	return jobs, rows.Err()
}

func (s *Store) Get(id int64) (*Job, error) {
	var j Job
	err := scanJob(s.db.QueryRow(
		fmt.Sprintf(`SELECT %s FROM job_queue WHERE id = ?`, jobColumns), id,
	), &j)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return &j, nil
}

func (s *Store) Delete(id int64) (bool, error) {
	res, err := s.db.Exec(
		`DELETE FROM job_queue WHERE id = ? AND status IN ('pending', 'failed', 'cancelled', 'paused')`, id,
	)
	if err != nil {
		return false, err
	}
	n, err := res.RowsAffected()
	if err != nil {
		return false, err
	}
	return n > 0, nil
}

func (s *Store) CancelPending() error {
	_, err := s.db.Exec(
		`UPDATE job_queue SET status = 'cancelled', params = ` + stripImageParams + `, completed_at = CURRENT_TIMESTAMP WHERE status = 'pending'`,
	)
	return err
}

func (s *Store) ResetRunningToPending() error {
	tx, err := s.db.Begin()
	if err != nil {
		return err
	}

	rows, err := tx.Query(
		`SELECT id, retry_count, max_retries FROM job_queue WHERE status = 'running'`,
	)
	if err != nil {
		tx.Rollback()
		return err
	}

	type runningJob struct {
		id         int64
		retryCount int
		maxRetries int
	}
	var running []runningJob
	for rows.Next() {
		var rj runningJob
		if err := rows.Scan(&rj.id, &rj.retryCount, &rj.maxRetries); err != nil {
			rows.Close()
			tx.Rollback()
			return err
		}
		running = append(running, rj)
	}
	rows.Close()
	if err := rows.Err(); err != nil {
		tx.Rollback()
		return err
	}

	for _, rj := range running {
		newRetryCount := rj.retryCount + 1
		if newRetryCount >= rj.maxRetries {
			if _, err := tx.Exec(
				`UPDATE job_queue SET status = 'paused', error = ?, retry_count = ? WHERE id = ?`,
				"paused: max retries reached after restart", newRetryCount, rj.id,
			); err != nil {
				tx.Rollback()
				return err
			}
		} else {
			nextRetry := time.Now().Add(backoffDuration(newRetryCount))
			if _, err := tx.Exec(
				`UPDATE job_queue SET status = 'pending', retry_count = ?, next_retry_at = ?, error = '' WHERE id = ?`,
				newRetryCount, nextRetry.UTC().Format("2006-01-02 15:04:05"), rj.id,
			); err != nil {
				tx.Rollback()
				return err
			}
		}
	}
	return tx.Commit()
}

func (s *Store) RequeueInterrupted(id int64) error {
	_, err := s.db.Exec(
		`UPDATE job_queue SET status = 'pending', next_retry_at = NULL, error = '' WHERE id = ? AND status = 'running'`,
		id,
	)
	return err
}

func (s *Store) IncrementRetry(id int64, retryCount, maxRetries int) error {
	newRetryCount := retryCount + 1
	if newRetryCount >= maxRetries {
		_, err := s.db.Exec(
			`UPDATE job_queue SET status = 'paused', retry_count = ?, error = 'paused: max retries reached', completed_at = CURRENT_TIMESTAMP WHERE id = ?`,
			newRetryCount, id,
		)
		return err
	}
	nextRetry := time.Now().Add(backoffDuration(newRetryCount))
	_, err := s.db.Exec(
		`UPDATE job_queue SET status = 'pending', retry_count = ?, next_retry_at = ?, error = '' WHERE id = ?`,
		newRetryCount, nextRetry.UTC().Format("2006-01-02 15:04:05"), id,
	)
	return err
}

func (s *Store) ResumePausedJobs() (int, error) {
	result, err := s.db.Exec(
		`UPDATE job_queue SET status = 'pending', retry_count = 0, next_retry_at = NULL, error = '' WHERE status = 'paused'`,
	)
	if err != nil {
		return 0, err
	}
	affected, _ := result.RowsAffected()
	return int(affected), nil
}

func (s *Store) RetryFailed(id int64) (bool, error) {
	result, err := s.db.Exec(
		`UPDATE job_queue SET status = 'pending', retry_count = 0, next_retry_at = NULL, error = '', progress = 0, progress_detail = CASE WHEN json_valid(progress_detail) AND json_type(progress_detail, '$.label') = 'text' THEN json_object('label', json_extract(progress_detail, '$.label')) ELSE '' END, result = '', started_at = NULL, completed_at = NULL WHERE id = ? AND status = 'failed'`,
		id,
	)
	if err != nil {
		return false, err
	}
	affected, _ := result.RowsAffected()
	return affected > 0, nil
}

func (s *Store) HasPausedJobs() (bool, error) {
	var count int
	err := s.db.QueryRow(`SELECT COUNT(*) FROM job_queue WHERE status = 'paused'`).Scan(&count)
	return count > 0, err
}

func (s *Store) ClearCompleted() error {
	_, err := s.db.Exec(`DELETE FROM job_queue
		WHERE status IN ('completed', 'cancelled')
		AND NOT (type = 'stylist_plan' AND source = 'stylist_planning')
		AND NOT (type = ? AND id IN (
			SELECT ref.value FROM settings AS st,
			json_each(CASE WHEN json_valid(st.value) THEN st.value ELSE '{}' END, '$.items') AS item,
			json_each(CASE WHEN item.type = 'object' THEN item.value ELSE '{}' END, '$.job_ids') AS ref
			WHERE st.key = ? AND ref.type = 'integer'
			AND json_type(CASE WHEN json_valid(st.value) THEN st.value ELSE '{}' END, '$.items') = 'array'
			AND json_type(CASE WHEN item.type = 'object' THEN item.value ELSE '{}' END, '$.job_ids') = 'array'
		))`, JobStylistFrame, collectionDraftSettingKey)
	return err
}

func backoffDuration(retryCount int) time.Duration {
	seconds := math.Pow(2, float64(retryCount)) * 5
	if seconds > 60 {
		seconds = 60
	}
	return time.Duration(seconds) * time.Second
}

func IsRetryableError(err error) bool {
	if err == nil {
		return false
	}
	msg := strings.ToLower(err.Error())
	return strings.Contains(msg, "connection refused") ||
		strings.Contains(msg, "timeout") ||
		strings.Contains(msg, "eof") ||
		strings.Contains(msg, "sd is not available") ||
		strings.Contains(msg, "connection reset") ||
		strings.Contains(msg, "no such host") ||
		strings.Contains(msg, "network is unreachable") ||
		strings.Contains(msg, "cannot assign requested address")
}

func (s *Store) LatestPlanning(source string) (*Job, error) {
	var id int64
	err := s.db.QueryRow("SELECT id FROM job_queue WHERE type = ? AND source = ? ORDER BY id DESC LIMIT 1", JobStylistPlan, source).Scan(&id)
	if err == sql.ErrNoRows {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	return s.Get(id)
}
func (s *Store) ConsumePlanning(id int64, source string) error {
	result, err := s.db.Exec("DELETE FROM job_queue WHERE id = ? AND type = ? AND source = ? AND status = ?", id, JobStylistPlan, source, StatusCompleted)
	if err != nil {
		return err
	}
	count, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if count == 0 {
		return fmt.Errorf("завершённый план не найден")
	}
	return nil
}
