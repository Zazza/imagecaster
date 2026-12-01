package queue

import (
	"encoding/json"
	"errors"
	"fmt"
	"sync"
	"testing"

	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/stretchr/testify/require"
)

const collectionCheckpointKey = "test_collection_draft"

func collectionBatchEnv(t *testing.T) (*Store, *Service) {
	t.Helper()
	db := openTestDB(t)
	t.Cleanup(func() { require.NoError(t, db.Close()) })
	store := NewStore(db)
	return store, NewService(store, &mockProcessor{}, &mockEmitter{})
}

func collectionBatchItems(count int) []BatchItem {
	items := make([]BatchItem, count)
	for i := range items {
		items[i] = BatchItem{Type: JobStylistFrame, Params: map[string]any{"shot": fmt.Sprintf("shot-%d", i)}, Source: "stylist", Label: fmt.Sprintf("Frame %d", i)}
	}
	return items
}

func collectionCheckpoint(ids []int64) (string, error) {
	data, err := json.Marshal(map[string]any{"status": "launched", "ids": ids})
	return string(data), err
}

func collectionStoredCheckpoint(t *testing.T, store *Store) string {
	t.Helper()
	var value string
	err := store.db.QueryRow(`SELECT value FROM settings WHERE key = ?`, collectionCheckpointKey).Scan(&value)
	require.NoError(t, err)
	return value
}

func TestCollectionBatchFiveHundredJobsCheckpointAndPinnedFolder(t *testing.T) {
	const shoots, frames = 50, 10
	store, service := collectionBatchEnv(t)
	folder := setActive(t, store, "collection folder")
	items := collectionBatchItems(shoots * frames)
	for i := range items {
		items[i].SessionID = folder
	}
	setActive(t, store, "different folder selected before launch")
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Zero(t, count)
	ids, err := service.EnqueueBatchWithCheckpoint(items, collectionCheckpointKey, "", collectionCheckpoint)
	require.NoError(t, err)
	require.Len(t, ids, shoots*frames)
	count, err = store.ActiveCount()
	require.NoError(t, err)
	require.Equal(t, shoots*frames, count)
	for i, id := range ids {
		job, err := store.Get(id)
		require.NoError(t, err)
		require.Equal(t, JobStylistFrame, job.Type)
		require.Equal(t, folder, job.SessionID)
		require.Equal(t, StatusPending, job.Status)
		require.Equal(t, "stylist", job.Source)
		require.JSONEq(t, fmt.Sprintf(`{"label":"Frame %d"}`, i), job.ProgressDetail)
	}
	checkpoint, err := collectionCheckpoint(ids)
	require.NoError(t, err)
	require.JSONEq(t, checkpoint, collectionStoredCheckpoint(t, store))
	_, err = service.EnqueueBatchWithCheckpoint(items, collectionCheckpointKey, "", collectionCheckpoint)
	require.ErrorIs(t, err, ErrCheckpointChanged)
	count, err = store.ActiveCount()
	require.NoError(t, err)
	require.Equal(t, shoots*frames, count)
}

func TestCollectionBatchFailureRollsBackEveryFrameAndCheckpoint(t *testing.T) {
	for _, failure := range []string{"checkpoint", "invalid later item", "second insert", "checkpoint write"} {
		t.Run(failure, func(t *testing.T) {
			store, service := collectionBatchEnv(t)
			const draft = `{"status":"ready"}`
			_, err := store.db.Exec(`INSERT INTO settings(key,value) VALUES (?,?)`, collectionCheckpointKey, draft)
			require.NoError(t, err)
			items := collectionBatchItems(2)
			checkpoint := collectionCheckpoint
			switch failure {
			case "checkpoint":
				checkpoint = func([]int64) (string, error) { return "", errors.New("cannot encode launched state") }
			case "invalid later item":
				items[1] = BatchItem{Type: JobTxt2Img, Params: generation.GenerateImageParams{}}
			case "second insert":
				_, err = store.db.Exec(`CREATE TRIGGER fail_collection_insert BEFORE INSERT ON job_queue WHEN NEW.params LIKE '%shot-1%' BEGIN SELECT RAISE(ABORT, 'injected queue failure'); END`)
				require.NoError(t, err)
			case "checkpoint write":
				_, err = store.db.Exec(`CREATE TRIGGER fail_collection_checkpoint BEFORE UPDATE ON settings WHEN NEW.key = 'test_collection_draft' BEGIN SELECT RAISE(ABORT, 'injected checkpoint failure'); END`)
				require.NoError(t, err)
			}
			ids, err := service.EnqueueBatchWithCheckpoint(items, collectionCheckpointKey, draft, checkpoint)
			require.Error(t, err)
			require.Empty(t, ids)
			count, err := store.ActiveCount()
			require.NoError(t, err)
			require.Zero(t, count)
			require.Equal(t, draft, collectionStoredCheckpoint(t, store))
		})
	}
}

func TestCollectionBatchConcurrentLaunchCompareAndSwap(t *testing.T) {
	store, service := collectionBatchEnv(t)
	const callers = 8
	var wg sync.WaitGroup
	errs := make(chan error, callers)
	start := make(chan struct{})
	for range callers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			<-start
			_, err := service.EnqueueBatchWithCheckpoint(collectionBatchItems(2), collectionCheckpointKey, "", collectionCheckpoint)
			errs <- err
		}()
	}
	close(start)
	wg.Wait()
	close(errs)
	winners := 0
	for err := range errs {
		if err == nil {
			winners++
			continue
		}
		require.ErrorIs(t, err, ErrCheckpointChanged)
	}
	require.Equal(t, 1, winners)
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Equal(t, 2, count)
}

func TestCollectionBatchRequiresItemsCheckpointKeyAndWriter(t *testing.T) {
	for _, invalid := range []string{"no items", "no key", "no checkpoint writer"} {
		t.Run(invalid, func(t *testing.T) {
			store, service := collectionBatchEnv(t)
			items, key, checkpoint := collectionBatchItems(1), collectionCheckpointKey, collectionCheckpoint
			switch invalid {
			case "no items":
				items = nil
			case "no key":
				key = ""
			case "no checkpoint writer":
				checkpoint = nil
			}
			ids, err := service.EnqueueBatchWithCheckpoint(items, key, "", checkpoint)
			require.Error(t, err)
			require.Empty(t, ids)
			count, err := store.ActiveCount()
			require.NoError(t, err)
			require.Zero(t, count)
		})
	}
}

func TestCollectionBatchDeletedPinnedFolderFallsBackToActiveFolder(t *testing.T) {
	store, service := collectionBatchEnv(t)
	deletedFolder := setActive(t, store, "folder removed during planning")
	activeFolder := setActive(t, store, "current folder")
	_, err := store.db.Exec(`DELETE FROM sessions WHERE id = ?`, deletedFolder)
	require.NoError(t, err)
	items := collectionBatchItems(2)
	for i := range items {
		items[i].SessionID = deletedFolder
	}
	ids, err := service.EnqueueBatchWithCheckpoint(items, collectionCheckpointKey, "", collectionCheckpoint)
	require.NoError(t, err)
	require.Len(t, ids, len(items))
	for _, id := range ids {
		job, err := store.Get(id)
		require.NoError(t, err)
		require.Equal(t, activeFolder, job.SessionID)
	}
}
