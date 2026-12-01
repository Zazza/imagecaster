package generation

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"

	"github.com/Zazza/imagecaster/internal/config"
	"github.com/Zazza/imagecaster/internal/kids"
	"github.com/Zazza/imagecaster/internal/llm"
	"github.com/Zazza/imagecaster/internal/logger"
	"github.com/Zazza/imagecaster/internal/sd"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestPlanningQueueIdleReleaseVerifiesRunningOwnerAndExternalGuards(t *testing.T) {
	const lowFreeBytes = 3 * (1 << 30)
	const enoughFreeBytes = 32 * (1 << 30)
	cases := []struct {
		name, ownerType, ownerStatus, otherRunning, sdStatus, trainingStatus string
		futureImages, missingOwner, wantSuccess                              bool
	}{
		{name: "own running planner may release idle SD", ownerType: "stylist_plan", ownerStatus: "running", wantSuccess: true},
		{name: "future image jobs wait behind verified planner", ownerType: "stylist_plan", ownerStatus: "running", futureImages: true, wantSuccess: true},
		{name: "running image cannot impersonate planner", ownerType: "stylist_frame", ownerStatus: "running", futureImages: true},
		{name: "pending planner cannot release idle SD", ownerType: "stylist_plan", ownerStatus: "pending", futureImages: true},
		{name: "missing owner cannot release idle SD", missingOwner: true, futureImages: true},
		{name: "other running image remains guarded", ownerType: "stylist_plan", ownerStatus: "running", otherRunning: "stylist_frame"},
		{name: "other running planner remains guarded", ownerType: "stylist_plan", ownerStatus: "running", otherRunning: "stylist_plan"},
		{name: "external SD queued remains guarded", ownerType: "stylist_plan", ownerStatus: "running", sdStatus: sd.JobQueued},
		{name: "external SD running remains guarded", ownerType: "stylist_plan", ownerStatus: "running", sdStatus: sd.JobRunning},
		{name: "external training queued remains guarded", ownerType: "stylist_plan", ownerStatus: "running", trainingStatus: "queued"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			db := openTestDB(t)
			require.NoError(t, db.SetSetting("llm_generate_model", plannerCaptionModel))
			var ownerID int64 = -1
			if !tc.missingOwner {
				res, err := db.DB().Exec(`INSERT INTO job_queue(type,status,source) VALUES (?,?,'stylist_planning')`, tc.ownerType, tc.ownerStatus)
				require.NoError(t, err)
				ownerID, err = res.LastInsertId()
				require.NoError(t, err)
			}
			if tc.otherRunning != "" {
				_, err := db.DB().Exec(`INSERT INTO job_queue(type,status) VALUES (?,'running')`, tc.otherRunning)
				require.NoError(t, err)
			}
			if tc.futureImages {
				_, err := db.DB().Exec(`INSERT INTO job_queue(type,status) VALUES ('stylist_frame','pending')`)
				require.NoError(t, err)
			}
			unloads := 0
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				w.Header().Set("Content-Type", "application/json")
				switch r.URL.Path {
				case "/api/sd/memory":
					free := float64(lowFreeBytes)
					if unloads > 0 {
						free = enoughFreeBytes
					}
					_ = json.NewEncoder(w).Encode(sd.MemoryStats{RAM: sd.MemoryPool{Free: enoughFreeBytes}, CUDA: &sd.CUDAMemory{System: sd.MemoryPool{Free: free}}})
				case "/api/sd/state":
					_ = json.NewEncoder(w).Encode(sd.ServerState{LoadedCheckpoint: "cached.safetensors"})
				case "/api/sd/jobs":
					assert.Empty(t, r.URL.Query().Get("client"))
					jobs := []sd.JobStatus{}
					if tc.sdStatus != "" {
						jobs = append(jobs, sd.JobStatus{ID: "foreign-sd", Client: "another-client", Status: tc.sdStatus})
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"jobs": jobs})
				case "/api/train/jobs":
					assert.Empty(t, r.URL.Query().Get("client"))
					jobs := []map[string]string{}
					if tc.trainingStatus != "" {
						jobs = append(jobs, map[string]string{"id": "foreign-training", "status": tc.trainingStatus})
					}
					_ = json.NewEncoder(w).Encode(map[string]any{"jobs": jobs})
				case "/api/sd/unload":
					assert.Equal(t, http.MethodPost, r.Method)
					unloads++
					w.WriteHeader(http.StatusNoContent)
				default:
					t.Errorf("unexpected operation %s %s", r.Method, r.URL.Path)
					w.WriteHeader(http.StatusNotFound)
				}
			}))
			defer server.Close()
			require.NoError(t, db.SetSetting("server_url", server.URL))
			client := &plannerModelLLM{installed: []llm.LLMModel{{ID: plannerText14B}}}
			svc := New(db, client, sd.New(server.URL+"/api/sd"), &config.Config{SDPromptModel: plannerCaptionModel}, t.TempDir(), &mockEmitter{}, kids.NewManager(db), &mockSessions{}, logger.New(nil))
			got, err := svc.ForPlanningQueue(context.Background(), ownerID).StylistPlannerModel()
			if tc.wantSuccess {
				require.NoError(t, err)
				assert.Equal(t, plannerText14B, got)
				assert.Equal(t, 1, unloads)
			} else {
				require.Error(t, err)
				assert.Empty(t, got)
				assert.Zero(t, unloads, "unsafe queue ownership or external work must prevent unloading")
			}
		})
	}
}
