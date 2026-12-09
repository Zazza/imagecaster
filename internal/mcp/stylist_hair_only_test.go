package mcp

import (
	"encoding/json"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	hoTestCut  = "a sleek low bun-XYZ"
	hoTestTint = "copper-XYZ"
	hoTestSuit = "a navy suit-XYZ"
)

var (
	hoTestSentence = regexp.MustCompile(`\.\s+|;\s*|\n+`)
	hoTestClause   = regexp.MustCompile(`[.;,\n]`)
	hoTestKept     = regexp.MustCompile(`(?i)unchanged|as in the original|\bkeep\w*|\bsame\b|preserv\w*|\bsta(?:y|ys|ying)\b|\bremain\w*|not (?:be )?chang\w*|\bintact\b|untouched|identical`)
	hoTestNegation = regexp.MustCompile(`(?i)\b(?:not|no|never|without|nothing|neither|nor)\b`)
	hoTestChange   = regexp.MustCompile(`(?i)\b(?:change\w*|restyl\w*|replac\w*|giv\w*|put\w*|wear\w*|add\w*|appl(?:y|ies|ied|ying)|remov\w*|recolou?r\w*|dy(?:e|ed|es|ing)|swap\w*|introduc\w*|trim\w*|shav\w*|bleach\w*|lighten\w*|darken\w*)\b`)
	hoTestIsHair   = regexp.MustCompile(`\b(?:hair|wig)`)
	hoTestItems    = []struct {
		name string
		item *regexp.Regexp
	}{
		{name: "hair color", item: regexp.MustCompile(`hair.{0,24}colou?r|colou?r.{0,24}hair`)},
		{name: "eyebrows", item: regexp.MustCompile(`\beyebrows?\b|\bbrows\b`)},
		{name: "clothing", item: regexp.MustCompile(`cloth|outfit|garment`)},
		{name: "jewelry", item: regexp.MustCompile(`jewel|accessor`)},
		{name: "makeup", item: regexp.MustCompile(`make-?up`)},
		{name: "headwear", item: regexp.MustCompile(`headwear|headgear|headdress|\bhats?\b`)},
		{name: "glasses", item: regexp.MustCompile(`glass|eyewear|spectacle`)},
	}
)

func hoTestAssert(t *testing.T, got, change string, colorChanges bool) {
	t.Helper()
	lower := strings.ToLower(got)
	change = strings.ToLower(change)
	assert.Contains(t, lower, "as in the original")
	sentences := hoTestSentence.Split(lower, -1)
	assert.True(t, slices.ContainsFunc(sentences, func(s string) bool {
		return strings.Contains(s, change) && hoTestIsHair.MatchString(s) && hoTestChange.MatchString(s)
	}), "the hairstyle must be the change: %q", got)
	mayChange := map[string]bool{"hair color": colorChanges, "eyebrows": colorChanges}
	for _, it := range hoTestItems {
		if mayChange[it.name] {
			continue
		}
		assert.True(t, slices.ContainsFunc(sentences, func(s string) bool {
			return it.item.MatchString(s) && hoTestKept.MatchString(s)
		}), "%s must stay as in the original: %q", it.name, got)
	}
	for _, clause := range hoTestClause.Split(lower, -1) {
		if !hoTestChange.MatchString(clause) || hoTestNegation.MatchString(clause) || hoTestKept.MatchString(clause) {
			continue
		}
		for _, it := range hoTestItems {
			if mayChange[it.name] {
				continue
			}
			assert.False(t, it.item.MatchString(clause), "%s must not be changed, got %q in %q", it.name, clause, got)
		}
	}
}

func TestBuildLookInstruction_HairOnlyKeepsEverythingButTheHair(t *testing.T) {
	t.Parallel()

	got, err := buildLookInstruction(Look{HairOnly: true, HairCut: hoTestCut})

	require.NoError(t, err)
	assert.Contains(t, got, hoTestCut)
	hoTestAssert(t, got, hoTestCut, false)
	assert.NotRegexp(t, `(?i)recolou?r|\bdy(?:e|ed|es|ing)\b`, got, "no hair color is given, so nothing is recolored")
	assert.NotRegexp(t, `(?i)\beyebrows?\b[^.;]*\b(?:shade|recolou?r|trim\w*|dy(?:e|ed)?)\b`, got, "the eyebrows stay as they are")
}

func TestBuildLookInstruction_HairOnlyWithHairColor(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name   string
		look   Look
		change string
	}{
		{name: "cut and color", look: Look{HairOnly: true, HairCut: hoTestCut, HairColor: hoTestTint}, change: hoTestCut},
		{name: "color only", look: Look{HairOnly: true, HairColor: hoTestTint}, change: hoTestTint},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := buildLookInstruction(tc.look)

			require.NoError(t, err)
			assert.Contains(t, got, hoTestTint)
			assert.Regexp(t, `(?i)\b(?:recolou?r\w*|re-colou?r|colou?r|dy(?:e|ed|es|ing))\b[^.;]*copper-xyz`, got, "the hair color changes")
			assert.Regexp(t, `(?i)\beyebrows?\b[^.;]*\bshade\b[^.;]*match\w*[^.;]*new hair`, got, "the eyebrows take a shade that matches the new hair")
			assert.NotRegexp(t, `(?i)\b(?:keep\w*|preserv\w*|unchanged|same|as in the original)\b[^.;]*\beyebrows?\b`, got, "the eyebrows are not kept")
			assert.NotRegexp(t, `(?i)\beyebrows?\b[^.;]*\b(?:unchanged|as before|not changed|identical)\b`, got, "the eyebrows are not kept")
			assert.NotRegexp(t, `(?i)\b(?:keep\w*|unchanged|same|as in the original)\b[^.;]*hair.{0,24}colou?r`, got, "the hair color is not kept")
			hoTestAssert(t, got, tc.change, true)
		})
	}
}

func TestBuildLookInstruction_HairOnlyNeedsAHairChange(t *testing.T) {
	t.Parallel()

	for _, tc := range []struct {
		name string
		look Look
	}{
		{name: "flag alone", look: Look{HairOnly: true}},
		{name: "flag with an outfit", look: Look{HairOnly: true, Outfit: hoTestSuit}},
		{name: "flag with other look fields", look: Look{HairOnly: true, Outfit: hoTestSuit, Headwear: "a red beret", Glasses: "round frames", Makeup: "red lipstick", Free: "freckles-XYZ"}},
		{name: "flag with blank hair fields", look: Look{HairOnly: true, HairCut: " \n ", HairColor: " \t "}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := buildLookInstruction(tc.look)

			require.Error(t, err)
			assert.Regexp(t, `(?i)прич[её]ск`, err.Error(), "the error must say that there is nothing to change in the hair")
			assert.Empty(t, got)
		})
	}
}

func TestBuildLookInstruction_HairOnlyIgnoresOutfit(t *testing.T) {
	t.Parallel()

	got, err := buildLookInstruction(Look{HairOnly: true, HairCut: hoTestCut, Outfit: hoTestSuit})

	require.NoError(t, err)
	assert.NotContains(t, got, hoTestSuit, "the outfit never reaches the instruction")
	assert.NotRegexp(t, `(?i)\b(?:replac\w*|swap\w*|put on|wear\w*)\b[^.;]*\b(?:cloth\w*|outfit|garment\w*)`, got, "the clothing is never replaced")
	hoTestAssert(t, got, hoTestCut, false)
}

func TestBuildLookInstruction_HairOnlyOffIsUnchanged(t *testing.T) {
	t.Parallel()

	look := Look{HairCut: "bob-XYZ", HairColor: "copper-XYZ", Outfit: "a navy suit", Headwear: "a red beret", Glasses: "round frames", Makeup: "red lipstick", Free: "freckles-XYZ"}
	off := look
	off.HairOnly = false
	want := "Change the hairstyle to bob-XYZ. " + stylistNoStrands + " Recolor the hair copper-XYZ. Replace the current clothing with a navy suit. Put on a red beret. Add round frames. Apply makeup: red lipstick. freckles-XYZ. " + stylistKeepSuffix
	for _, tc := range []struct {
		name string
		look Look
	}{{name: "flag absent", look: look}, {name: "flag false", look: off}} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()

			got, err := buildLookInstruction(tc.look)

			require.NoError(t, err)
			assert.Equal(t, want, got)
			assert.NotContains(t, strings.ToLower(got), "as in the original")
			assert.NotContains(t, strings.ToLower(got), "brows")
		})
	}
}

func TestLook_HairOnlyJSON(t *testing.T) {
	t.Parallel()

	var look Look
	require.NoError(t, json.Unmarshal([]byte(`{"hair_only":true,"hair_cut":"bob"}`), &look))
	assert.True(t, look.HairOnly)
	raw, err := json.Marshal(Look{HairCut: "bob"})
	require.NoError(t, err)
	assert.JSONEq(t, `{"hair_cut":"bob"}`, string(raw))
}

func TestStylistTrySchema_HairOnly(t *testing.T) {
	t.Parallel()

	s := NewServer(Deps{})
	RegisterTools(s)
	tool, ok := s.tools["stylist_try"]
	require.True(t, ok)
	input, ok := tool.InputSchema["properties"].(map[string]any)
	require.True(t, ok)
	look, ok := input["look"].(map[string]any)
	require.True(t, ok)
	fields, ok := look["properties"].(map[string]any)
	require.True(t, ok)
	field, ok := fields["hair_only"].(map[string]any)
	require.True(t, ok, "look must describe hair_only")
	assert.Equal(t, "boolean", field["type"])
	description, _ := field["description"].(string)
	assert.Regexp(t, `(?i)hair_cut|hair_color`, description, "the description must say what hair_only needs")
	assert.Contains(t, tool.Description, "hair_only")
	assert.Contains(t, stylistPromptText, "hair_only")
}

func TestStylistTry_HairOnlyReachesTheEdit(t *testing.T) {
	t.Parallel()
	eng := &fakeStylist{}
	sess := &fakeSessions{}
	s, _ := styNewServer(t, eng, sess)
	photo, data := styWritePhoto(t)

	m, _ := styCall(t, s, "stylist_try", map[string]any{"photo_path": photo, "look": map[string]any{"hair_only": true, "hair_cut": hoTestCut, "outfit": hoTestSuit}, "variants": float64(2)})

	edits := eng.editCalls()
	require.Len(t, edits, 2)
	for i, c := range edits {
		assert.Equal(t, data, styDecodeB64(t, c.image), "call %d must use the original photo", i)
		assert.Equal(t, m["instruction"], c.instruction)
		assert.Contains(t, c.instruction, hoTestCut)
		assert.NotContains(t, c.instruction, hoTestSuit)
		hoTestAssert(t, c.instruction, hoTestCut, false)
	}
	assert.Len(t, sess.namedCalls(), 2)
}

func TestStylistTry_HairOnlyWithHairColorReachesTheEdit(t *testing.T) {
	t.Parallel()
	eng := &fakeStylist{}
	s, _ := styNewServer(t, eng, &fakeSessions{})
	photo, _ := styWritePhoto(t)

	_, err := styExec(s, "stylist_try", map[string]any{"photo_path": photo, "look": map[string]any{"hair_only": true, "hair_cut": hoTestCut, "hair_color": hoTestTint}, "variants": float64(1)})

	require.NoError(t, err)
	edits := eng.editCalls()
	require.Len(t, edits, 1)
	assert.Contains(t, edits[0].instruction, hoTestTint)
	hoTestAssert(t, edits[0].instruction, hoTestCut, true)
}

func TestStylistTry_HairOnlyWithoutHairChangeIsRefused(t *testing.T) {
	t.Parallel()
	photo, _ := styWritePhoto(t)

	for _, tc := range []struct {
		name string
		look map[string]any
	}{
		{name: "flag alone", look: map[string]any{"hair_only": true}},
		{name: "flag with an outfit only", look: map[string]any{"hair_only": true, "outfit": "a navy suit"}},
		{name: "flag with blank hair fields", look: map[string]any{"hair_only": true, "hair_cut": "  ", "hair_color": " "}},
		{name: "flag that is not a boolean", look: map[string]any{"hair_only": "yes", "hair_cut": "bob"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			eng := &fakeStylist{}
			sess := &fakeSessions{}
			s, _ := styNewServer(t, eng, sess)

			_, err := styExec(s, "stylist_try", map[string]any{"photo_path": photo, "look": tc.look})

			require.Error(t, err)
			assert.Empty(t, eng.editCalls())
			assert.Empty(t, sess.namedCalls())
			if tc.name != "flag that is not a boolean" {
				assert.Regexp(t, `(?i)прич[её]ск`, err.Error())
			}
		})
	}
}

func TestStylistTry_HairOnlyWithGarmentIsRefused(t *testing.T) {
	t.Parallel()
	photo, _ := styWritePhoto(t)
	garment, _ := garmentWrite(t)

	for _, tc := range []struct {
		name string
		look map[string]any
	}{
		{name: "cut only", look: map[string]any{"hair_only": true, "hair_cut": hoTestCut}},
		{name: "color only", look: map[string]any{"hair_only": true, "hair_color": hoTestTint}},
		{name: "cut with an ignored outfit", look: map[string]any{"hair_only": true, "hair_cut": hoTestCut, "outfit": hoTestSuit}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			eng := &garmentStylist{fakeStylist: &fakeStylist{}}
			sess := &fakeSessions{}
			s, _ := styNewServer(t, eng, sess)

			_, err := styExec(s, "stylist_try", map[string]any{"photo_path": photo, "garment_path": garment, "look": tc.look, "variants": float64(2)})

			require.EqualError(t, err, hairOnlyGarmentErr)
			plain, tries := eng.calls()
			assert.Zero(t, plain, "no plain edit may run")
			assert.Empty(t, tries, "no try-on edit may run")
			assert.Empty(t, sess.namedCalls(), "no variant may be saved")
		})
	}
}

func TestStylistTry_HairOnlyOffKeepsTheUsualLook(t *testing.T) {
	t.Parallel()
	photo, _ := styWritePhoto(t)
	const want = "Change the hairstyle to bob-XYZ. " + stylistNoStrands + " Replace the current clothing with a navy suit. " + stylistKeepSuffix

	for _, tc := range []struct {
		name string
		look map[string]any
	}{
		{name: "flag absent", look: map[string]any{"hair_cut": "bob-XYZ", "outfit": "a navy suit"}},
		{name: "flag false", look: map[string]any{"hair_only": false, "hair_cut": "bob-XYZ", "outfit": "a navy suit"}},
	} {
		t.Run(tc.name, func(t *testing.T) {
			t.Parallel()
			eng := &fakeStylist{}
			sess := &fakeSessions{}
			s, _ := styNewServer(t, eng, sess)

			m, _ := styCall(t, s, "stylist_try", map[string]any{"photo_path": photo, "look": tc.look, "variants": float64(1)})

			edits := eng.editCalls()
			require.Len(t, edits, 1)
			assert.Equal(t, want, edits[0].instruction)
			assert.Equal(t, want, m["instruction"])
			assert.Len(t, sess.namedCalls(), 1)
		})
	}
}
