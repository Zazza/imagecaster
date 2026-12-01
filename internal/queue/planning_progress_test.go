package queue

import (
	"encoding/json"
	"testing"

	"github.com/Zazza/imagecaster/internal/stylist"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const planningProgressLabel = "Stylist: retained planning label"

func planningProgressFixture() stylist.PlanningProgress {
	return stylist.PlanningProgress{
		Stage: "repairing_shot", Series: 2, SeriesCount: 3, Shot: 3, ShotCount: 4,
		Attempt: 2, MaxAttempts: 2, Field: "framing", Shoot: 2, ShootCount: 3,
	}
}

func TestPlanningProgressUpdatesOnlyMatchingRunningPlanAndRetainsLabel(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()
	store := NewStore(db)
	emitter := &mockEmitter{}
	svc := NewService(store, &mockProcessor{}, emitter)
	id, err := store.CreateLabeled(JobStylistPlan, `{}`, "stylist_planning", planningProgressLabel)
	require.NoError(t, err)
	require.NoError(t, store.UpdateStatus(id, StatusRunning, ""))
	neighbor, err := store.CreateLabeled(JobStylistPlan, `{}`, "stylist_planning", "Other planning label")
	require.NoError(t, err)
	require.NoError(t, store.UpdateStatus(neighbor, StatusRunning, ""))
	neighborBefore := sfGet(t, store, neighbor)
	before := sfGet(t, store, id)
	progress := planningProgressFixture()

	svc.UpdatePlanningProgress(id, progress)

	got := sfGet(t, store, id)
	assert.Equal(t, StatusRunning, got.Status)
	assert.Equal(t, before.Progress, got.Progress, "planning stages must not invent percentage completion")
	assert.Equal(t, planningProgressLabel, sfLabelOf(t, got.ProgressDetail))
	var detail struct {
		Planning stylist.PlanningProgress `json:"planning"`
	}
	require.NoError(t, json.Unmarshal([]byte(got.ProgressDetail), &detail))
	assert.Equal(t, progress, detail.Planning)
	assert.Equal(t, neighborBefore, sfGet(t, store, neighbor), "an update must be confined to the specified job ID")
	assert.Equal(t, 1, emitter.countEvent(EventQueueChanged))
}

func TestPlanningProgressRejectsStaleAndOtherJobUpdates(t *testing.T) {
	cases := []struct {
		name   string
		typ    JobType
		status JobStatus
	}{
		{"pending", JobStylistPlan, StatusPending},
		{"paused", JobStylistPlan, StatusPaused},
		{"completed", JobStylistPlan, StatusCompleted},
		{"failed", JobStylistPlan, StatusFailed},
		{"cancelled", JobStylistPlan, StatusCancelled},
		{"running image", JobTxt2Img, StatusRunning},
		{"running frame", JobStylistFrame, StatusRunning},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openTestDB(t)
			defer db.Close()
			store := NewStore(db)
			emitter := &mockEmitter{}
			svc := NewService(store, &mockProcessor{}, emitter)
			id, err := store.CreateLabeled(tc.typ, `{}`, "test", planningProgressLabel)
			require.NoError(t, err)
			require.NoError(t, store.UpdateStatus(id, tc.status, "retained state"))
			before := sfGet(t, store, id)

			svc.UpdatePlanningProgress(id, planningProgressFixture())

			assert.Equal(t, before, sfGet(t, store, id), "late progress must not alter or revive the job")
			assert.Zero(t, emitter.countEvent(EventQueueChanged), "ignored progress must not announce a queue change")
		})
	}
}

func TestPlanningProgressMissingJobDoesNotEmitChange(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()
	emitter := &mockEmitter{}
	svc := NewService(NewStore(db), &mockProcessor{}, emitter)
	const absentJobID = 991
	svc.UpdatePlanningProgress(absentJobID, planningProgressFixture())
	assert.Zero(t, emitter.countEvent(EventQueueChanged))
}
