package stylist

import (
	"encoding/json"
	"errors"
	"fmt"

	"github.com/Zazza/imagecaster/internal/promptutil"
)

func suggestCountInstructions(system string, sizes []int, frames int) string {
	return system + fmt.Sprintf(" Return exactly %d series, with shots array lengths %v in that order, %d shots total. Each shot is a separate array entry, not an example for multiple frames.", len(sizes), sizes, frames)
}

func requestSuggestionBatched(chat Ideas, model, system string, input suggestPromptInput, skeleton []Series, sizes []int) (string, string, error) {
	raw, target, err := requestSuggestion(chat, model, suggestCountInstructions(system, sizes, input.Request.Plan.Frames), input, suggestResponseBudget(skeleton))
	if !errors.Is(err, errSuggestContext) {
		return raw, target, err
	}
	if len(skeleton) <= 1 {
		return requestSuggestionWithoutOptionalOverflow(chat, model, suggestCountInstructions(system, sizes, input.Request.Plan.Frames), input, suggestResponseBudget(skeleton))
	}
	var combined SuggestResult
	for index, locked := range skeleton {
		part := input
		part.Constraints = input.Constraints[index : index+1]
		part.Request.Plan.Frames = len(locked.Shots)
		instructions := system
		if index > 0 {
			first := combined.Series[0]
			reference := suggestPromptSeries{}
			if input.Request.Plan.Aspects["outfit"] == "" {
				reference.Outfit = first.Outfit
			}
			if input.Request.Plan.Aspects["hair"] == "" {
				reference.Hair = first.Hair
			}
			if input.Request.Plan.Aspects["makeup"] == "" {
				reference.Makeup = first.Makeup
			}
			if input.Request.Plan.Aspects["background"] == "" {
				reference.Background = first.Background
				reference.Place = first.Place
			}
			part.Reference = &suggestPlanReference{Concept: combined.Concept, Light: combined.Light, Focus: combined.Focus, Series: reference}
			instructions += " This is another series of the same accepted shoot. Preserve reference.concept, light and focus exactly. Match reference.series location and wardrobe unless explicit wish or locked constraints require a difference. Express the accepted lighting and intention in direction."
		}
		text, _, err := requestSuggestionWithoutOptionalOverflow(chat, model, suggestCountInstructions(instructions, []int{len(locked.Shots)}, len(locked.Shots)), part, suggestResponseBudget([]Series{locked}))
		if err != nil {
			return "", "", err
		}
		if len(text) > suggestMaxResponseBytes {
			return "", "", errors.New("ответ автоподбора слишком большой")
		}
		var response SuggestResult
		if err := json.Unmarshal([]byte(promptutil.ExtractJSON(text)), &response); err != nil {
			return "", "", fmt.Errorf("ИИ вернул некорректный план: %w", err)
		}
		if index == 0 {
			combined = response
			combined.Series = nil
		}
		if len(response.Series) == 0 {
			combined.Series = append(combined.Series, Series{})
		} else {
			combined.Series = append(combined.Series, response.Series[0])
		}
	}
	encoded, err := json.Marshal(combined)
	return string(encoded), input.Request.Target, err
}

func requestSuggestionWithoutOptionalOverflow(chat Ideas, model, system string, input suggestPromptInput, output int) (string, string, error) {
	for {
		raw, target, err := requestSuggestion(chat, model, system, input, output)
		if !errors.Is(err, errSuggestContext) || len(input.PreviousConcepts) == 0 {
			return raw, target, err
		}
		input.PreviousConcepts = input.PreviousConcepts[1:]
	}
}
