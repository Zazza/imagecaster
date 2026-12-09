package stylist

import (
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
)

func TestStylePromptIsProse(t *testing.T) {
	t.Parallel()
	prose := "A close-up portrait of a woman sitting by a window in soft daylight. She wears a loose linen shirt and looks slightly past the camera. The room is quiet and the background falls out of focus."
	tags := "close-up, 1woman, sitting by a window, soft daylight, loose linen shirt, looking at viewer, depth of field, masterpiece, best quality"

	assert.True(t, StylePromptIsProse(prose), "a style written in sentences")
	assert.False(t, StylePromptIsProse(tags), "a style written as tags")
	assert.False(t, StylePromptIsProse(""), "an empty style prompt is not prose")
	assert.False(t, StylePromptIsProse("photo, BREAK, a woman in a café, natural light"), "BREAK means tag grammar even in long text")
	assert.False(t, StylePromptIsProse("a woman in a café (natural light:1.2), {photorealistic}, sharp focus"), "weights and braces mean tag grammar")
}

func TestStyledFramePromptFollowsTheStyleNotTheModel(t *testing.T) {
	t.Parallel()
	series := Series{Outfit: "white shirt", Hair: "low bun", Background: "plain light grey studio backdrop"}
	shot := Shot{Pose: "facing camera", Framing: "close"}

	proseStyle := "A close-up portrait of a woman sitting by a window in soft daylight. She wears a loose linen shirt and looks slightly past the camera. The room is quiet and the background falls out of focus."
	tagStyle := "close-up, 1woman, sitting by a window, soft daylight, loose linen shirt, looking at viewer, depth of field"

	unknown := "some-model-nobody-knows.gguf"
	onProse := StyledFramePromptFor(unknown, proseStyle, "", "a woman, dark hair", series, shot)
	onTags := StyledFramePromptFor(unknown, tagStyle, "", "a woman, dark hair", series, shot)

	assert.NotContains(t, onProse, ", BREAK, ", "a prose style gets a prose frame even on an unknown model")
	assert.Contains(t, onProse, ". Wearing ", "sentences, not a comma list")
	assert.NotContains(t, onTags, ". ", "a tag style gets a tag frame even on an unknown model")
	assert.Contains(t, onTags, ", white shirt, ", "a comma list of tags")
	assert.True(t, strings.HasPrefix(onTags, "close-up, head and shoulders"), onTags)

	onKnownProseModel := StyledFramePromptFor("Moss-Image", proseStyle, "", "a woman, dark hair", series, shot)
	assert.Equal(t, onProse, onKnownProseModel, "a prose style is written the same way on a known prose model")
}
