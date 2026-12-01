package stylist

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func generalRecoveryObject(t *testing.T, reply string) map[string]any {
	t.Helper()
	var value map[string]any
	require.NoError(t, json.Unmarshal([]byte(reply), &value))
	return value
}

func generalRecoveryHasString(value any, wanted string) bool {
	switch value := value.(type) {
	case string:
		return value == wanted
	case map[string]any:
		for _, child := range value {
			if generalRecoveryHasString(child, wanted) {
				return true
			}
		}
	case []any:
		for _, child := range value {
			if generalRecoveryHasString(child, wanted) {
				return true
			}
		}
	}
	return false
}

func TestSuggestGeneralRecoveryRepairsOnlyInvalidSeriesFields(t *testing.T) {
	invalid := map[string]any{
		"outfit": "a blonde woman in a cotton jacket", "hair": "Wavy Brown Hair",
		"makeup": "", "background": "ночная улица возле театра",
		"direction": "English photographic light, composition and focus instructions", "place": "unknown-place",
	}
	corrected := map[string]any{
		"outfit": "white linen shirt, navy trousers, canvas shoes", "hair": "loose braid",
		"makeup": "soft smoky eye makeup", "background": "a quiet library",
		"direction": "Soft window light, deep focus, relaxed composition", "place": "indoor",
	}
	cases := []struct {
		name   string
		fields []string
	}{
		{"outfit", []string{"outfit"}}, {"hair", []string{"hair"}},
		{"makeup", []string{"makeup"}}, {"background", []string{"background"}},
		{"direction", []string{"direction"}}, {"place", []string{"place"}},
		{"several fields", []string{"outfit", "hair", "background"}},
		{"all fields", []string{"outfit", "hair", "makeup", "background", "direction", "place"}},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			req := autoTestRequest()
			req.Plan.Frames = seriesRecoveryFrames
			initial := generalRecoveryObject(t, contextReplyForFrames(t, req.Plan.Frames))
			first := autoTestSeries(initial)
			first["shots"].([]any)[0].(map[string]any)["pose"] = "Original retained pose"
			expected := generalRecoveryObject(t, recoveryJSON(t, initial))
			for _, field := range tc.fields {
				first[field] = invalid[field]
				autoTestSeries(expected)[field] = corrected[field]
			}
			repair := generalRecoveryObject(t, recoveryJSON(t, first))
			for field, value := range corrected {
				repair[field] = value
			}
			repair["shots"] = []any{recoveryShot("Unexpected new pose", "walking beside a chair, looking aside", "full")}
			chat := &scriptedChat{replies: []string{recoveryJSON(t, initial), recoveryJSON(t, repair)}}
			got, err := Suggest(chat, "planner", req, mustBase(t), autoTestOptions())
			require.NoError(t, err)
			require.Len(t, chat.calls, 2, "valid original shots must not require new shot calls")
			var want SuggestResult
			require.NoError(t, json.Unmarshal([]byte(recoveryJSON(t, expected)), &want))
			for index := range want.Series {
				want.Series[index].Slot = index
			}
			assert.Equal(t, want.Series, got.Series, "repair must preserve valid fields, original shots, and neighboring series")
			assert.Equal(t, want.Concept, got.Concept)
			assert.Equal(t, want.Light, got.Light)
			assert.Equal(t, want.Focus, got.Focus)
			feedback := generalRecoveryObject(t, chat.calls[1].user)
			for _, field := range tc.fields {
				if rejected := invalid[field].(string); rejected != "" {
					assert.True(t, generalRecoveryHasString(feedback, rejected), "structured repair input must contain exact rejected %s", field)
				}
			}
			assertContextBudget(t, chat.calls[1])
		})
	}
}

func TestSuggestGeneralRecoveryUsesLatestSeriesFailure(t *testing.T) {
	const initialDirection = "English photographic light, composition and focus instructions"
	const retryDirection = "Неоновый свет у окна"
	const repairedDirection = "Soft window light, deep focus, relaxed composition"
	initial := generalRecoveryObject(t, autoTestReply(t, nil))
	autoTestSeries(initial)["direction"] = initialDirection
	retry := generalRecoveryObject(t, recoveryJSON(t, autoTestSeries(initial)))
	retry["direction"] = retryDirection
	repaired := generalRecoveryObject(t, recoveryJSON(t, retry))
	repaired["direction"] = repairedDirection
	chat := &scriptedChat{replies: []string{recoveryJSON(t, initial), recoveryJSON(t, retry), recoveryJSON(t, repaired)}}
	got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
	require.NoError(t, err)
	require.Len(t, chat.calls, 1+recoveryMaxAttempts)
	assert.Equal(t, repairedDirection, got.Series[0].Direction)
	assert.True(t, generalRecoveryHasString(generalRecoveryObject(t, chat.calls[1].user), initialDirection))
	latest := generalRecoveryObject(t, chat.calls[2].user)
	assert.True(t, generalRecoveryHasString(latest, retryDirection), "second repair must identify its own rejected value")
	assert.False(t, generalRecoveryHasString(latest, initialDirection), "obsolete rejection must not replace the latest feedback")
}

func TestSuggestGeneralRecoverySeriesBudgetNeverInstallsFallback(t *testing.T) {
	const rejectedPlace = "unknown-place"
	initial := generalRecoveryObject(t, autoTestReply(t, nil))
	autoTestSeries(initial)["place"] = rejectedPlace
	invalidSeries := recoveryJSON(t, autoTestSeries(initial))
	chat := &scriptedChat{replies: []string{recoveryJSON(t, initial), invalidSeries, invalidSeries}}
	got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
	require.Error(t, err)
	assert.Nil(t, got)
	require.Len(t, chat.calls, 1+recoveryMaxAttempts)
	for _, call := range chat.calls[1:] {
		assert.True(t, generalRecoveryHasString(generalRecoveryObject(t, call.user), rejectedPlace))
		assertContextBudget(t, call)
	}
}

func TestSuggestGeneralRecoveryMalformedPlanRetriesWithinBudget(t *testing.T) {
	for _, malformed := range []string{"not json", `{"concept":"unfinished"`} {
		t.Run(malformed, func(t *testing.T) {
			chat := &scriptedChat{replies: []string{malformed, autoTestReply(t, nil)}}
			got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
			require.NoError(t, err)
			require.Len(t, chat.calls, 2)
			require.Len(t, got.Series, 1)
			assert.Equal(t, "Standing", got.Series[0].Shots[0].Pose)
			for _, call := range chat.calls {
				assertContextBudget(t, call)
			}
		})
	}
	chat := &scriptedChat{replies: []string{"not json", "not json", "not json"}}
	got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
	require.Error(t, err)
	assert.Nil(t, got)
	assert.GreaterOrEqual(t, len(chat.calls), 2, "malformed plans must get a recovery attempt")
	assert.LessOrEqual(t, len(chat.calls), 1+recoveryMaxAttempts, "malformed plans must have a finite retry budget")
}

func TestSuggestGeneralRecoveryTransportFailureDoesNotRetry(t *testing.T) {
	for _, afterMalformed := range []bool{false, true} {
		t.Run(map[bool]string{false: "initial request", true: "recovery request"}[afterMalformed], func(t *testing.T) {
			chat := &scriptedChat{failureAt: 1}
			if afterMalformed {
				chat.replies = []string{"not json"}
				chat.failureAt++
			}
			got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
			require.ErrorContains(t, err, "supplement unavailable")
			assert.Nil(t, got)
			assert.Len(t, chat.calls, chat.failureAt)
		})
	}
}

func TestSuggestGeneralRecoveryShotFeedbackContainsRejectedData(t *testing.T) {
	const requestedFrames = 3
	before := recoveryShot("Before", "standing beside a chair, looking aside", "full")
	after := recoveryShot("After", "walking along the wall, arms relaxed", "knee")
	bad := recoveryShot("Rejected original pose", "a blonde woman standing beside a chair", "unknown")
	replacement := recoveryShot("New pose", "turning sideways with one hand resting on a chair", "knee")
	req := autoTestRequest()
	req.Plan.Frames = requestedFrames
	chat := &scriptedChat{replies: []string{autoTestReply(t, func(plan map[string]any) {
		autoTestSeries(plan)["shots"] = []any{before, bad, after}
	}), recoveryJSON(t, replacement)}}
	got, err := Suggest(chat, "planner", req, mustBase(t), autoTestOptions())
	require.NoError(t, err)
	require.Len(t, chat.calls, 2)
	var want []Shot
	require.NoError(t, json.Unmarshal([]byte(recoveryJSON(t, []any{before, replacement, after})), &want))
	assert.Equal(t, want, got.Series[0].Shots, "invalid shot may be replaced as a whole; valid neighbors must be retained")
	input := generalRecoveryObject(t, chat.calls[1].user)
	for _, rejected := range []string{bad["pose"].(string), bad["prompt"].(string), bad["framing"].(string)} {
		assert.True(t, generalRecoveryHasString(input, rejected), "shot repair must carry structured rejected data: %s", rejected)
	}
	var reference struct {
		Existing []Shot `json:"existing_shots"`
	}
	require.NoError(t, json.Unmarshal([]byte(chat.calls[1].user), &reference))
	require.Len(t, reference.Existing, 2, "rejected shot must not be used as valid reference")
	assert.Equal(t, want[0].Prompt, reference.Existing[0].Prompt)
	assert.Equal(t, want[0].Framing, reference.Existing[0].Framing)
	assert.Equal(t, want[2].Prompt, reference.Existing[1].Prompt)
	assert.Equal(t, want[2].Framing, reference.Existing[1].Framing)
	assertContextBudget(t, chat.calls[1])
}

func TestSuggestGeneralRecoveryKeepsSuccessfulFieldCorrectionAcrossRetries(t *testing.T) {
	const rejectedOutfit = "a blonde woman in a cotton jacket"
	const rejectedMakeup = "румяна и тёмная помада"
	const repairedOutfit = "white linen shirt, navy trousers, canvas shoes"
	const repairedMakeup = "matte neutral makeup"
	initial := generalRecoveryObject(t, autoTestReply(t, nil))
	originalShots := recoveryJSON(t, autoTestSeries(initial)["shots"])
	autoTestSeries(initial)["outfit"] = rejectedOutfit
	autoTestSeries(initial)["makeup"] = rejectedMakeup
	chat := &scriptedChat{replies: []string{
		recoveryJSON(t, initial),
		recoveryJSON(t, map[string]any{"outfit": repairedOutfit, "makeup": rejectedMakeup}),
		recoveryJSON(t, map[string]any{"outfit": "red silk dress, sandals", "makeup": repairedMakeup}),
	}}
	got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
	require.NoError(t, err)
	require.Len(t, chat.calls, 1+recoveryMaxAttempts)
	assert.Equal(t, repairedOutfit, got.Series[0].Outfit, "later repair must retain the successful earlier correction")
	assert.Equal(t, repairedMakeup, got.Series[0].Makeup)
	assert.JSONEq(t, originalShots, recoveryJSON(t, got.Series[0].Shots))
	latest := generalRecoveryObject(t, chat.calls[2].user)
	assert.True(t, generalRecoveryHasString(latest, rejectedMakeup))
	assert.False(t, generalRecoveryHasString(latest, rejectedOutfit))
}
