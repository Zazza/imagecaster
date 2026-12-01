package queue

import (
	"database/sql"
	"encoding/json"
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const restartCollectionDraftKey = "stylist_collection_draft"

func restartCollectionJob(t *testing.T, store *Store, jobType JobType, status JobStatus, result string) int64 {
	t.Helper()
	id, err := store.Create(jobType, `{}`, "stylist")
	require.NoError(t, err)
	_, err = store.db.Exec(`UPDATE job_queue SET status = ?, result = ? WHERE id = ?`, status, result, id)
	require.NoError(t, err)
	return id
}

func restartCollectionSetting(t *testing.T, db *sql.DB, value string) {
	t.Helper()
	_, err := db.Exec(`INSERT INTO settings(key, value) VALUES (?, ?) ON CONFLICT(key) DO UPDATE SET value = excluded.value`, restartCollectionDraftKey, value)
	require.NoError(t, err)
}

func restartCollectionDraft(t *testing.T, db *sql.DB, shoots ...[]int64) {
	t.Helper()
	items := make([]map[string]any, len(shoots))
	for i, ids := range shoots {
		items[i] = map[string]any{"id": i + 1, "job_ids": ids}
	}
	raw, err := json.Marshal(map[string]any{"status": "launched", "items": items})
	require.NoError(t, err)
	restartCollectionSetting(t, db, string(raw))
}

func TestStore_ClearCompletedPreservesCollectionResultsAcrossRestarts(t *testing.T) {
	const shootCount, framesPerShoot, finishedShoots = 3, 4, 2
	db := openTestDB(t)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	store := NewStore(db)
	shoots := make([][]int64, shootCount)
	wantResults := make(map[int64]string)
	wantStatuses := make(map[int64]JobStatus)
	wantFrameIDs := make(map[int64]int64)
	for shoot := range shootCount {
		for frame := range framesPerShoot {
			status := StatusPending
			result := ""
			if shoot < finishedShoots {
				status = StatusCompleted
				frameID := int64(shoot*framesPerShoot + frame + 1)
				result = fmt.Sprintf(`{"session_item_id":%d,"file_path":"/sessions/stylist/shoot-%d/frame-%d.png","frame":{"id":%d,"shot":"frame-%d"}}`, frameID, shoot, frame, frameID, frame)
			} else if frame == 0 {
				status = StatusRunning
			}
			id := restartCollectionJob(t, store, JobStylistFrame, status, result)
			shoots[shoot] = append(shoots[shoot], id)
			wantResults[id], wantStatuses[id] = result, status
			if shoot < finishedShoots {
				wantFrameIDs[id] = int64(shoot*framesPerShoot + frame + 1)
			}
		}
	}
	restartCollectionDraft(t, db, shoots...)

	for _, restart := range []string{"first restart", "second restart"} {
		t.Run(restart, func(t *testing.T) {
			store = NewStore(db)
			require.NoError(t, store.ClearCompleted())
			for shoot, ids := range shoots {
				jobs, err := store.Results(ids)
				require.NoError(t, err)
				assert.Len(t, jobs, framesPerShoot, "shoot %d must keep all frames", shoot)
				for _, job := range jobs {
					assert.Equal(t, wantStatuses[job.ID], job.Status)
					assert.Equal(t, wantResults[job.ID], job.Result, "frame result %d must survive cleanup", job.ID)
					if job.Status == StatusCompleted {
						var result struct {
							Frame struct {
								ID int64 `json:"id"`
							} `json:"frame"`
						}
						require.NoError(t, json.Unmarshal([]byte(job.Result), &result))
						assert.Equal(t, wantFrameIDs[job.ID], result.Frame.ID)
					}
				}
			}
		})
	}
}

func TestStore_ClearCompletedRetainsOnlyReferencedStylistFrames(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	store := NewStore(db)
	retained := []int64{
		restartCollectionJob(t, store, JobStylistFrame, StatusCompleted, `{"file_path":"/completed.png"}`),
		restartCollectionJob(t, store, JobStylistFrame, StatusCancelled, ""),
	}
	removed := []int64{
		restartCollectionJob(t, store, JobStylistFrame, StatusCompleted, `{"file_path":"/unrelated.png"}`),
		restartCollectionJob(t, store, JobStylistFrame, StatusCancelled, ""),
	}
	referencedOrdinary := []int64{
		restartCollectionJob(t, store, JobTxt2Img, StatusCompleted, `{"file_path":"/ordinary.png"}`),
		restartCollectionJob(t, store, JobTxt2Img, StatusCancelled, ""),
	}
	removed = append(removed, referencedOrdinary...)
	references := append(append([]int64{}, retained...), referencedOrdinary...)
	restartCollectionDraft(t, db, references)

	require.NoError(t, store.ClearCompleted())
	jobs, err := store.Results(retained)
	require.NoError(t, err)
	assert.Len(t, jobs, len(retained))
	jobs, err = store.Results(removed)
	require.NoError(t, err)
	assert.Empty(t, jobs, "ordinary jobs and frames outside the current collection must still be removed")

	restartCollectionSetting(t, db, "")
	require.NoError(t, NewStore(db).ClearCompleted())
	jobs, err = store.Results(retained)
	require.NoError(t, err)
	assert.Empty(t, jobs, "clearing the draft must release completed and cancelled frames")
}

func TestStore_ClearCompletedUsesCurrentCollectionDraft(t *testing.T) {
	db := openTestDB(t)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	store := NewStore(db)
	previous := restartCollectionJob(t, store, JobStylistFrame, StatusCompleted, `{"file_path":"/previous.png"}`)
	restartCollectionDraft(t, db, []int64{previous})
	require.NoError(t, store.ClearCompleted())
	current := restartCollectionJob(t, store, JobStylistFrame, StatusCompleted, `{"file_path":"/current.png"}`)
	restartCollectionDraft(t, db, []int64{current})

	require.NoError(t, NewStore(db).ClearCompleted())
	jobs, err := store.Results([]int64{previous, current})
	require.NoError(t, err)
	require.Len(t, jobs, 1)
	assert.Equal(t, current, jobs[0].ID, "a replacement collection must release the previous collection's frames")
}

func TestStore_ClearCompletedHandlesMissingOrInvalidCollectionDraft(t *testing.T) {
	for _, tc := range []struct {
		name    string
		value   string
		missing bool
	}{
		{name: "missing", missing: true},
		{name: "empty"},
		{name: "malformed", value: `{"items":[`},
		{name: "null", value: `null`},
		{name: "empty object", value: `{}`},
		{name: "empty items", value: `{"items":[]}`},
	} {
		t.Run(tc.name, func(t *testing.T) {
			db := openTestDB(t)
			t.Cleanup(func() { require.NoError(t, db.Close()) })
			store := NewStore(db)
			id := restartCollectionJob(t, store, JobStylistFrame, StatusCompleted, `{"file_path":"/unreferenced.png"}`)
			if !tc.missing {
				restartCollectionSetting(t, db, tc.value)
			}
			require.NoError(t, store.ClearCompleted())
			jobs, err := store.Results([]int64{id})
			require.NoError(t, err)
			assert.Empty(t, jobs)
		})
	}
}
