package stylist

import (
	"encoding/json"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

type collectionChunkChat struct {
	t     *testing.T
	calls []contextChatCall
}

func (c *collectionChunkChat) Chat(_ string, system, user string, _ float64, tokens int) (string, error) {
	c.calls = append(c.calls, contextChatCall{system: system, user: user, maxTokens: tokens})
	var input struct {
		Request struct {
			Plan struct {
				Frames int `json:"frames"`
			} `json:"plan"`
		} `json:"request"`
	}
	require.NoError(c.t, json.Unmarshal([]byte(user), &input))
	require.Positive(c.t, input.Request.Plan.Frames, "each planning chunk must explicitly request its own frames")
	return contextReplyForFrames(c.t, input.Request.Plan.Frames), nil
}

func TestCollectionLogicalShootTwentyFourFramesSplitsWithoutLosingProfileOrConstraints(t *testing.T) {
	const profileTail = "PROFILE TAIL: deep focus preserves terrace architecture and exact wool texture."
	const target = "preset:photographic-collection"
	description := strings.Repeat("Photographic continuity and deep focus. ", 30) + profileTail
	req := autoTestRequest()
	req.Target = target
	req.Plan.Frames = MaxFrames
	req.Plan.Wish = "All twenty-four poses must be retained. Preserve original identity and the requested expression."
	req.Plan.Aspects = map[string]AspectChoice{"hair": {Mode: ModeCustom, Text: "neat braided bun", TextRu: "аккуратный плетёный пучок"}}
	options := []ShootOption{{ID: target, Name: "Full photographic profile", Model: "installed-model", Category: "stylist_photo", Description: description}}
	before, err := json.Marshal(req)
	require.NoError(t, err)
	chat := &collectionChunkChat{t: t}
	result, err := Suggest(chat, "planner", req, mustBase(t), options)
	require.NoError(t, err, "a divisible 24-frame shoot must use bounded requests")
	require.NotNil(t, result)
	require.Greater(t, len(chat.calls), 1)
	frames := 0
	for _, series := range result.Series {
		frames += len(series.Shots)
		require.Equal(t, "neat braided bun", series.Hair)
	}
	require.Equal(t, MaxFrames, frames)
	require.Equal(t, target, result.Target)
	for i, call := range chat.calls {
		assertContextBudget(t, call)
		require.Contains(t, call.user, description, "chunk %d retains full selected profile", i)
		require.Contains(t, call.user, req.Plan.Wish, "chunk %d retains full wish", i)
		require.Contains(t, call.user, "neat braided bun", "chunk %d retains exact manual constraint", i)
		if i > 0 {
			for _, continuity := range []string{result.Concept, result.Light, result.Focus} {
				require.Contains(t, call.user, continuity, "chunk %d retains first accepted shoot intent", i)
			}
		}
	}
	after, err := json.Marshal(req)
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(after))
}

func TestCollectionPreviousConceptsReachThePlanner(t *testing.T) {
	req := autoTestRequest()
	req.PreviousConcepts = []string{"Previous night terrace shoot", "Previous bright wool studio shoot"}
	before, err := json.Marshal(req)
	require.NoError(t, err)
	chat := &contextRecordingChat{reply: autoTestReply(t, nil)}
	result, err := Suggest(chat, "planner", req, mustBase(t), autoTestOptions())
	require.NoError(t, err)
	require.NotNil(t, result)
	require.NotEmpty(t, chat.calls)
	for _, call := range chat.calls {
		assertContextBudget(t, call)
		for _, concept := range req.PreviousConcepts {
			require.Contains(t, call.user, concept)
		}
	}
	after, err := json.Marshal(req)
	require.NoError(t, err)
	require.JSONEq(t, string(before), string(after))
}
