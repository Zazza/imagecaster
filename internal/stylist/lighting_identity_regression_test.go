package stylist

import (
	"errors"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestLightingHighlightsDoNotChangeIdentity(t *testing.T) {
	for _, text := range []string{
		"soft specular highlights on fabric",
		"controlled highlights and shadows",
		"chestnut wood background",
		"soft window light with subtle highlights across the coat",
		"gentle lighting with subtle highlights",
	} {
		t.Run(text, func(t *testing.T) {
			assert.False(t, Forbidden(text), "photographic light and set materials do not describe identity")
		})
	}
}

func TestLightingHighlightsDoNotHideIdentityChanges(t *testing.T) {
	for _, text := range []string{
		"blonde hair with soft specular highlights on fabric",
		"hair with blonde highlights",
		"highlights in her hair",
		"controlled highlights and shadows, blue eyes",
		"soft window light, highlights in her hair",
		"loose waves with highlights",
		"soft window light, man bun with highlights",
	} {
		t.Run(text, func(t *testing.T) {
			assert.True(t, Forbidden(text), "lighting vocabulary must not bypass identity protection")
		})
	}
}

func TestSuggestionPhotographicHighlightsAreContextual(t *testing.T) {
	for _, text := range []string{
		"highlights and balanced contrast",
		"soft highlights and balanced contrast",
		"warm rim highlights",
		"highlight contours with soft shadows",
		"highlights on the face from window light",
		"specular highlights on satin",
	} {
		t.Run(text, func(t *testing.T) {
			assert.NoError(t, validSuggestText(text))
		})
	}
}

func TestSuggestionHighlightsStillProtectHairAndIdentity(t *testing.T) {
	for _, text := range []string{
		"blonde highlights",
		"highlights in her hair",
		"loose waves with highlights",
		"soft highlights, blue eyes",
	} {
		t.Run(text, func(t *testing.T) {
			assert.Error(t, validSuggestText(text))
		})
	}
	assert.Error(t, validSuggestAspectText("loose waves with highlights", AspectHair))
	assert.Error(t, validSuggestAspectText("soft highlights", AspectHair))
}

func TestSuggestionRepairFeedbackMatchesContextualRule(t *testing.T) {
	for _, field := range []string{"direction", "prompt"} {
		err := suggestFieldError(0, field, "описание", "highlights", errors.New("validation failed"))
		var fieldErr *suggestSeriesFieldError
		require.ErrorAs(t, err, &fieldErr)
		assert.Empty(t, fieldErr.feedback.MatchedText)
	}
	err := suggestFieldError(0, string(AspectHair), "причёска", "loose waves with highlights", validSuggestAspectText("loose waves with highlights", AspectHair))
	var fieldErr *suggestSeriesFieldError
	require.ErrorAs(t, err, &fieldErr)
	assert.Equal(t, "highlights", fieldErr.feedback.MatchedText)
}

func TestActualRejectedPoseDoesNotInventBodyShape(t *testing.T) {
	const prompt = "Model sitting gracefully on a chair, one leg elegantly crossed over the other, holding the fabric of the dress with both hands to reveal a glimpse of the body, looking towards the camera with a seductive gaze"
	assert.NoError(t, validSuggestText(prompt))
	assert.Nil(t, suggestShotFailures(Shot{Prompt: prompt, Framing: "knee"}, false))
	for _, text := range []string{"curvy figure", "slim woman", "thin legs", "athletic build", "body shape", "фигура", "стройная"} {
		assert.Error(t, validSuggestText(text), text)
	}
}

func TestShotIdentityFailureShowsMatchedText(t *testing.T) {
	failure := suggestShotFailures(Shot{Prompt: "standing with blue eyes and a slim figure", Framing: "full"}, false)
	require.NotNil(t, failure)
	require.NotEmpty(t, failure.Errors)
	assert.Equal(t, "blue eyes", failure.Errors[0].MatchedText)
	assert.Contains(t, validateSuggestShot(Shot{Prompt: "standing with blue eyes", Framing: "full"}, false).Error(), "blue eyes")
}

func TestSuggestAcceptsUnseenPhotographicHighlightsWording(t *testing.T) {
	for _, direction := range []string{
		"soft window light with subtle highlights across the coat",
		"gentle lighting with subtle highlights",
	} {
		t.Run(direction, func(t *testing.T) {
			chat := &fakeChat{reply: autoTestReply(t, func(plan map[string]any) {
				autoTestSeries(plan)["direction"] = direction
			})}
			got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
			require.NoError(t, err)
			require.NotNil(t, got)
			assert.Equal(t, direction, got.Series[0].Direction)
			assert.Equal(t, 1, chat.calls)
		})
	}
}

func TestSuggestRejectsHairHighlightsEvenWithSafeLighting(t *testing.T) {
	for _, hair := range []string{"loose waves with highlights", "highlights in her hair"} {
		t.Run(hair, func(t *testing.T) {
			chat := &fakeChat{reply: autoTestReply(t, func(plan map[string]any) {
				plan["light"] = "soft specular highlights on fabric"
				autoTestSeries(plan)["hair"] = hair
			})}
			got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
			require.Error(t, err)
			assert.Nil(t, got)
		})
	}
}

func TestSuggestAcceptsPhotographicHighlightsWithoutRepair(t *testing.T) {
	const light = "soft specular highlights on fabric, controlled highlights and shadows"
	const direction = "Controlled highlights and shadows reveal the wool texture, soft specular highlights on fabric"
	const background = "chestnut wood background"
	chat := &fakeChat{reply: autoTestReply(t, func(plan map[string]any) {
		plan["light"] = light
		autoTestSeries(plan)["direction"] = direction
		autoTestSeries(plan)["background"] = background
	})}
	got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
	require.NoError(t, err, "valid photographic lighting must reach the final proposal")
	require.NotNil(t, got)
	require.Len(t, got.Series, 1)
	assert.Equal(t, light, got.Light)
	assert.Equal(t, direction, got.Series[0].Direction)
	assert.Equal(t, background, got.Series[0].Background)
	assert.Equal(t, 1, chat.calls, "a valid proposal must not trigger bounded identity repair")
}

func TestStudioLightDoesNotHideHairColorHighlights(t *testing.T) {
	for _, hair := range []string{
		"ponytail with caramel highlights under soft studio light",
		"updo with caramel highlights under soft studio light",
	} {
		t.Run(hair, func(t *testing.T) {
			assert.True(t, Forbidden(hair))
		})
	}
}

func TestSuggestRejectsHairColorHighlightsUnderStudioLight(t *testing.T) {
	const direction = "Controlled highlights and shadows reveal the wool texture, soft specular highlights on fabric"
	for _, hair := range []string{
		"ponytail with caramel highlights under soft studio light",
		"updo with caramel highlights under soft studio light",
	} {
		t.Run(hair, func(t *testing.T) {
			chat := &fakeChat{reply: autoTestReply(t, func(plan map[string]any) {
				plan["light"] = "soft specular highlights on fabric"
				autoTestSeries(plan)["direction"] = direction
				autoTestSeries(plan)["hair"] = hair
			})}
			got, err := Suggest(chat, "planner", autoTestRequest(), mustBase(t), autoTestOptions())
			require.Error(t, err)
			assert.Nil(t, got)
		})
	}
}
