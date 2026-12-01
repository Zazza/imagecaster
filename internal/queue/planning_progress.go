package queue

import (
	"encoding/json"

	"github.com/Zazza/imagecaster/internal/stylist"
)

func (s *Service) UpdatePlanningProgress(id int64, progress stylist.PlanningProgress) error {
	raw, err := json.Marshal(progress)
	if err != nil {
		return err
	}
	result, err := s.store.db.Exec(`UPDATE job_queue SET progress_detail = json_set(
		CASE WHEN json_valid(progress_detail) THEN progress_detail ELSE '{}' END,
		'$.planning', json(?)) WHERE id = ? AND type = ? AND status = ?`,
		string(raw), id, JobStylistPlan, StatusRunning)
	if err != nil {
		return err
	}
	changed, err := result.RowsAffected()
	if err != nil {
		return err
	}
	if changed > 0 {
		s.emit.Emit(EventQueueChanged)
	}
	return nil
}
