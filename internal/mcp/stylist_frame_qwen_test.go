package mcp

import (
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestRunShootFrame_BareModelOnQwenImage(t *testing.T) {
	t.Parallel()
	sh := &fakeShooter{}
	sess := &fakeSessions{}
	p := sqFrameParams()
	p.Base, p.Model = "Qwen-Image", "qwen_image_2.1-Q8_0"

	res, err := runShootFrame(sh, sess, &stubFaceEng{}, nil, p, nil)
	require.NoError(t, err, "a bare Qwen-Image frame takes its settings from the shoot table")
	require.NotZero(t, res.ID)
	calls := sh.genCalls()
	require.Len(t, calls, 1)
	assert.Equal(t, []string{"qwen_image_2.1-Q8_0"}, calls[0].SelectedModels)
	assert.Equal(t, "euler", calls[0].Sampler)
	assert.Equal(t, 20, calls[0].Steps)
	assert.InDelta(t, 6.0, calls[0].CfgScale, 1e-9)
}
