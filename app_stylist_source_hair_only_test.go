package main

import (
	"encoding/json"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/Zazza/imagecaster/internal/generation"
	"github.com/Zazza/imagecaster/internal/mcp"
	"github.com/Zazza/imagecaster/internal/queue"
	"github.com/Zazza/imagecaster/internal/serverclient"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const srcHairTestPrepared = "Change the hairstyle to a short bob-XYZ"

var srcHairTestInstructions = []string{"Короткий боб (парик).", "Низкий пучок."}

var (
	srcHairTestSentence = regexp.MustCompile(`\.\s+|;\s*|\n+`)
	srcHairTestClause   = regexp.MustCompile(`[.;,\n]`)
	srcHairTestKept     = regexp.MustCompile(`(?i)unchanged|as in the original|\bkeep\w*|\bsame\b|preserv\w*|\bsta(?:y|ys|ying)\b|\bremain\w*|not (?:be )?chang\w*|\bintact\b|untouched|identical`)
	srcHairTestNegation = regexp.MustCompile(`(?i)\b(?:not|no|never|without|nothing|neither|nor)\b`)
	srcHairTestChange   = regexp.MustCompile(`(?i)\b(?:change\w*|restyl\w*|replac\w*|giv\w*|put\w*|wear\w*|add\w*|appl(?:y|ies|ied|ying)|remov\w*|recolou?r\w*|dy(?:e|ed|es|ing)|swap\w*|introduc\w*|trim\w*|shav\w*|bleach\w*|lighten\w*|darken\w*)\b`)
	srcHairTestIsHair   = regexp.MustCompile(`\b(?:hair|wig)`)
	srcHairTestItems    = []struct {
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

type srcHairTestEngine struct {
	*editTestEngine
	referenceImage, referenceInstruction string
	referenceEditor                      *generation.PostEditorParams
	hairImage, hairInstruction           string
	hairCalls                            int
}

var _ stylistReferenceEditEngine = (*srcHairTestEngine)(nil)

func (e *srcHairTestEngine) PrepareSourcePose(image, instruction string) (string, error) {
	e.prepareCalls++
	e.prepareImage, e.prepareInstruction = image, instruction
	return srcHairTestPrepared, nil
}

func (e *srcHairTestEngine) PrepareSourceHair(image, instruction string) (string, error) {
	e.hairCalls++
	e.hairImage, e.hairInstruction = image, instruction
	return srcHairTestPrepared, nil
}

func (e *srcHairTestEngine) StylistReferenceEdit(image, instruction string, _ *int64, editor *generation.PostEditorParams) (*generation.GenerateImageResult, error) {
	e.calls++
	e.referenceImage, e.referenceInstruction, e.referenceEditor = image, instruction, editor
	return e.result, e.err
}

func srcHairTestRequest(t *testing.T, hairOnly bool) StylistSourceShootRequest {
	t.Helper()
	req := sourceTestRequest(t)
	req.HairOnly = hairOnly
	req.Instructions = append([]string(nil), srcHairTestInstructions...)
	return req
}

func srcHairTestJobJSON(t *testing.T, p mcp.ShootFrameParams) map[string]any {
	t.Helper()
	raw, err := json.Marshal(p)
	require.NoError(t, err)
	var out map[string]any
	require.NoError(t, json.Unmarshal(raw, &out))
	return out
}

func srcHairTestAssert(t *testing.T, got string) {
	t.Helper()
	lower := strings.ToLower(got)
	assert.Contains(t, lower, "as in the original")
	sentences := srcHairTestSentence.Split(lower, -1)
	assert.True(t, slices.ContainsFunc(sentences, func(s string) bool {
		return strings.Contains(s, strings.ToLower(srcHairTestPrepared)) && srcHairTestIsHair.MatchString(s) && srcHairTestChange.MatchString(s)
	}), "the hairstyle must be the change: %q", got)
	for _, it := range srcHairTestItems {
		assert.True(t, slices.ContainsFunc(sentences, func(s string) bool {
			return it.item.MatchString(s) && srcHairTestKept.MatchString(s)
		}), "%s must stay as in the original: %q", it.name, got)
	}
	for _, clause := range srcHairTestClause.Split(lower, -1) {
		if !srcHairTestChange.MatchString(clause) || srcHairTestNegation.MatchString(clause) || srcHairTestKept.MatchString(clause) {
			continue
		}
		for _, it := range srcHairTestItems {
			assert.False(t, it.item.MatchString(clause), "%s must not be changed, got %q in %q", it.name, clause, got)
		}
	}
}

func srcHairTestRun(t *testing.T, p mcp.ShootFrameParams) (*srcHairTestEngine, *mcp.ShootFrameResult) {
	t.Helper()
	base, sessions, _ := editRunFixture()
	eng := &srcHairTestEngine{editTestEngine: base}
	raw, err := json.Marshal(p)
	require.NoError(t, err)
	var stored mcp.ShootFrameParams
	require.NoError(t, json.Unmarshal(raw, &stored), "the queue keeps job parameters as JSON")
	res, err := runStylistEdit(eng, sessions, stored, func() bool { return false })
	require.NoError(t, err)
	return eng, res
}

func TestSourceVariantsHairOnlyQueuesEveryInstructionWithTheMode(t *testing.T) {
	st, q, sessions := newLsStore(), &spQueue{}, sourceTestSession()
	req := srcHairTestRequest(t, true)

	res, err := enqueueSourceVariants(st, q, sessions, false, req)

	require.NoError(t, err)
	require.NotNil(t, res)
	assert.Empty(t, res.Error)
	assert.Equal(t, []int64{101, 102}, res.JobIDs)
	assert.Equal(t, res.JobIDs, lastShootIDs(st))
	assert.Equal(t, 1, sessions.imports, "the original is imported once")
	require.Len(t, q.jobs, len(req.Instructions))
	for i, job := range q.jobs {
		p := job.params
		assert.Equal(t, queue.JobStylistFrame, job.jobType)
		assert.Equal(t, stylistPageSource, job.source)
		assert.Equal(t, editSourceItem, p.SourceItemID)
		assert.Equal(t, editSourceSession, p.SourceSessionID)
		assert.True(t, p.SourcePose)
		assert.Contains(t, p.EditInstruction, req.Instructions[i], "the planned hairstyle stays in the job")
		assert.Equal(t, true, srcHairTestJobJSON(t, p)["hair_only"], "job %d must be queued with hair_only", i)
	}
	stored, err := loadShootParams(st)
	require.NoError(t, err)
	for _, id := range res.JobIDs {
		frame, ok := stored.Frames[strconv.FormatInt(id, 10)]
		require.True(t, ok, "job %d must have persisted parameters", id)
		assert.Equal(t, true, srcHairTestJobJSON(t, frame.Params)["hair_only"], "a reshoot after a restart must keep the mode")
	}
}

func TestSourceVariantsHairOnlyReachesTheEditWithTheHairOnlyWording(t *testing.T) {
	for _, tc := range []struct {
		name     string
		hairOnly bool
	}{
		{name: "hair only", hairOnly: true},
		{name: "poses as before", hairOnly: false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			q := &spQueue{}
			res, err := enqueueSourceVariants(newLsStore(), q, sourceTestSession(), false, srcHairTestRequest(t, tc.hairOnly))
			require.NoError(t, err)
			require.NotEmpty(t, res.JobIDs)
			for _, job := range q.jobs {
				eng, out := srcHairTestRun(t, job.params)
				assert.Equal(t, "exact-source-image", eng.referenceImage, "the edit starts from the original photo")
				assert.Equal(t, out.Prompt, eng.referenceInstruction, "the wording that reaches the editor is the reported prompt")
				assert.Contains(t, eng.referenceInstruction, srcHairTestPrepared, "the planned hairstyle is not lost")
				if !tc.hairOnly {
					assert.Equal(t, srcHairTestPrepared+stylistEditPreserve, eng.referenceInstruction)
					assert.NotContains(t, strings.ToLower(eng.referenceInstruction), "as in the original")
					continue
				}
				srcHairTestAssert(t, eng.referenceInstruction)
			}
		})
	}
}

func TestSourceVariantsHairOnlyKeepsIdentityOptional(t *testing.T) {
	cards := []serverclient.Person{{Name: "selina_test_z", Lora: "selina_test_z", Base: "Z-Image", DisplayName: "Селина", Gender: "woman", Trigger: "selina_test_woman", Identity: true}}
	for _, tc := range []struct {
		name     string
		person   string
		faceSwap bool
	}{
		{name: "no person"},
		{name: "person with the LoRA", person: "Селина"},
		{name: "person with the LoRA and the face swap", person: "Селина", faceSwap: true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			plain, hair := srcHairTestRequest(t, false), srcHairTestRequest(t, true)
			plain.Person, hair.Person = tc.person, tc.person
			plain.FaceSwap, hair.FaceSwap = tc.faceSwap, tc.faceSwap
			if tc.person != "" {
				var err error
				plain.target, err = resolveSourcePerson(cards, plain)
				require.NoError(t, err)
				hair.target, err = resolveSourcePerson(cards, hair)
				require.NoError(t, err)
			}
			plainQueue, hairQueue := &spQueue{}, &spQueue{}
			_, err := enqueueSourceVariants(newLsStore(), plainQueue, sourceTestSession(), false, plain)
			require.NoError(t, err)
			_, err = enqueueSourceVariants(newLsStore(), hairQueue, sourceTestSession(), false, hair)
			require.NoError(t, err)
			require.Len(t, hairQueue.jobs, len(hair.Instructions))
			for i, job := range hairQueue.jobs {
				want, got := srcHairTestJobJSON(t, plainQueue.jobs[i].params), srcHairTestJobJSON(t, job.params)
				_, ok := want["hair_only"]
				assert.False(t, ok, "a request without the mode keeps queuing jobs without the key")
				assert.Equal(t, true, got["hair_only"])
				delete(got, "hair_only")
				assert.Equal(t, want, got, "the mode changes nothing but hair_only")
			}
			first := hairQueue.jobs[0].params
			assert.Equal(t, tc.faceSwap, first.FaceSwap)
			if tc.person == "" {
				assert.Empty(t, first.Person)
				assert.False(t, first.FacePass)
				return
			}
			assert.Contains(t, first.Prompt, "<lora:selina_test_z:1>")
			assert.True(t, first.FacePass)
		})
	}
}

func TestSourceVariantsHairOnlyJSONContract(t *testing.T) {
	t.Run("the shoot request reads hair_only and stays without the key when off", func(t *testing.T) {
		var req StylistSourceShootRequest
		require.NoError(t, json.Unmarshal([]byte(`{"instructions":["a"],"hair_only":true}`), &req))
		assert.True(t, req.HairOnly)
		raw, err := json.Marshal(StylistSourceShootRequest{Instructions: []string{"a"}})
		require.NoError(t, err)
		assert.NotContains(t, string(raw), "hair_only", "the old pages keep sending requests without the key")
	})
	t.Run("the plan request reads hair_only and stays without the key when off", func(t *testing.T) {
		var p generation.SourcePosePlanParams
		require.NoError(t, json.Unmarshal([]byte(`{"count":3,"locale":"ru","hair_only":true}`), &p))
		assert.True(t, p.HairOnly)
		raw, err := json.Marshal(generation.SourcePosePlanParams{Count: 3, Locale: "ru"})
		require.NoError(t, err)
		assert.NotContains(t, string(raw), "hair_only")
	})
}

type srcHairPrepareSpyEngine struct {
	*editTestEngine
	poseCalls, hairCalls       int
	poseImage, poseInstruction string
	hairImage, hairInstruction string
}

func (e *srcHairPrepareSpyEngine) PrepareSourcePose(image, instruction string) (string, error) {
	e.poseCalls++
	e.poseImage, e.poseInstruction = image, instruction
	return "POSE prepare keeps the arms as in the original.", nil
}

func (e *srcHairPrepareSpyEngine) PrepareSourceHair(image, instruction string) (string, error) {
	e.hairCalls++
	e.hairImage, e.hairInstruction = image, instruction
	return "HAIR prepare changes only the hairstyle to a bob.", nil
}

func TestStylistEditHairOnlyPreparesWithTheHairPrompt(t *testing.T) {
	base, sessions, p := editRunFixture()
	eng := &srcHairPrepareSpyEngine{editTestEngine: base}
	p.SourcePose, p.HairOnly = true, true
	p.EditInstruction = "Каре с прямыми прядями по бокам."
	res, err := runStylistEdit(eng, sessions, p, func() bool { return false })
	require.NoError(t, err)
	assert.Zero(t, eng.poseCalls, "hair-only must not use the pose prepare prompt")
	assert.Equal(t, 1, eng.hairCalls)
	assert.Equal(t, sessions.image, eng.hairImage)
	assert.Equal(t, p.EditInstruction, eng.hairInstruction)
	assert.Contains(t, res.Prompt, "HAIR prepare changes only the hairstyle to a bob.")
	assert.NotContains(t, res.Prompt, "POSE prepare")
	assert.Contains(t, res.Prompt, mcp.StylistHairOnlySuffix)
}

func TestStylistEditSourcePoseWithoutHairOnlyKeepsThePosePrompt(t *testing.T) {
	base, sessions, p := editRunFixture()
	eng := &srcHairPrepareSpyEngine{editTestEngine: base}
	p.SourcePose = true
	p.EditInstruction = "Обе руки свободно опущены."
	res, err := runStylistEdit(eng, sessions, p, func() bool { return false })
	require.NoError(t, err)
	assert.Zero(t, eng.hairCalls, "a plain pose edit must not use the hair prepare prompt")
	assert.Equal(t, 1, eng.poseCalls)
	assert.Equal(t, sessions.image, eng.poseImage)
	assert.Contains(t, res.Prompt, "POSE prepare keeps the arms as in the original.")
	assert.NotContains(t, res.Prompt, "HAIR prepare")
}

func TestStylistEditHairOnlyWithoutPrepareCapabilityFails(t *testing.T) {
	eng, sessions, p := editRunFixture()
	p.SourcePose, p.HairOnly = true, true
	res, err := runStylistEdit(eng, sessions, p, func() bool { return false })
	require.Error(t, err)
	assert.Nil(t, res)
	assert.Contains(t, err.Error(), "подготовка поз исходного фото недоступна")
	assert.Zero(t, eng.calls)
	assert.Empty(t, sessions.savedImage)
}
