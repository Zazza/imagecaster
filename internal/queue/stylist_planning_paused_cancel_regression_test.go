package queue

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestService_CancelPausedStylistPlanningLeavesPausedFramesUnchanged(t *testing.T) {
	db := openTestDB(t)
	defer db.Close()
	store := NewStore(db)
	emitter := &mockEmitter{}
	svc := NewService(store, &mockProcessor{}, emitter)
	var cleaned []int64
	svc.SetJobCleanup(func(id int64) { cleaned = append(cleaned, id) })
	planningID, err := store.Create(JobStylistPlan, `{}`, "stylist_planning")
	require.NoError(t, err)
	require.NoError(t, store.UpdateStatus(planningID, StatusPaused, "paused after restart"))
	frameID, err := store.Create(JobStylistFrame, `{}`, "stylist")
	require.NoError(t, err)
	require.NoError(t, store.UpdateStatus(frameID, StatusPaused, "paused frame"))

	assert.NoError(t, svc.CancelJob(planningID))
	planning, err := store.Get(planningID)
	require.NoError(t, err)
	require.NotNil(t, planning)
	assert.Equal(t, StatusCancelled, planning.Status)
	assert.Equal(t, []int64{planningID}, cleaned)
	assert.True(t, emitter.hasEvent(EventQueueChanged))

	assert.Error(t, svc.CancelJob(frameID))
	frame, err := store.Get(frameID)
	require.NoError(t, err)
	require.NotNil(t, frame)
	assert.Equal(t, StatusPaused, frame.Status)
	assert.Equal(t, "paused frame", frame.Error)
	assert.Equal(t, []int64{planningID}, cleaned)
}
