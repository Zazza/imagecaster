package main

import (
	"testing"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/stylist"
	"github.com/stretchr/testify/require"
)

func TestStylistCollectionRPCLaunchUsesCurrentHistoryFolderAndKeepsItOnRetry(t *testing.T) {
	service, db, store, q := collectionTestEnv(t, func(req stylist.SuggestRequest) (*stylist.SuggestResult, error) {
		return collectionTestPlan("launch history folder", req.Plan.Frames), nil
	})
	app := &App{presets: db, queueSvc: q, config: &config.Config{LLMUrl: "http://127.0.0.1:8080", SDUrl: "http://127.0.0.1:8080"}}
	app.collectionOnce.Do(func() { app.collection = service })
	preparationFolder, err := db.CreateSession("Open when planning starts")
	require.NoError(t, err)
	launchFolder, err := db.CreateSession("Open when launching frames")
	require.NoError(t, err)
	retryFolder, err := db.CreateSession("Open after launch")
	require.NoError(t, err)
	clientFolder, err := db.CreateSession("Client supplied folder must be ignored")
	require.NoError(t, err)
	require.NoError(t, db.SetActiveSession(preparationFolder.ID))
	req := collectionTestRequest(2, 2)
	req.SessionID = clientFolder.ID
	_, err = app.StylistCollectionStart(req)
	require.NoError(t, err)
	state := collectionWait(t, service, "ready")
	require.NoError(t, db.SetActiveSession(launchFolder.ID))
	ids, err := app.StylistCollectionLaunch(state.Revision)
	require.NoError(t, err)
	require.Len(t, ids, 4)
	for _, id := range ids {
		job, err := store.Get(id)
		require.NoError(t, err)
		require.Equal(t, launchFolder.ID, job.SessionID)
	}
	require.NoError(t, db.SetActiveSession(retryFolder.ID))
	launched := collectionWait(t, service, "launched")
	retryIDs, err := app.StylistCollectionLaunch(launched.Revision)
	require.NoError(t, err)
	require.Equal(t, ids, retryIDs)
	count, err := store.ActiveCount()
	require.NoError(t, err)
	require.Len(t, ids, count)
	for _, id := range retryIDs {
		job, err := store.Get(id)
		require.NoError(t, err)
		require.Equal(t, launchFolder.ID, job.SessionID)
	}
}
