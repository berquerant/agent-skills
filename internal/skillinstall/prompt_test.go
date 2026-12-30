package skillinstall_test

import (
	"os"
	"testing"

	"github.com/berquerant/agent-skills/internal/skillinstall"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestStartupPromptMatchesREADME(t *testing.T) {
	readme, err := os.ReadFile("../../README.md")
	require.NoError(t, err)

	prompt := skillinstall.StartupPrompt()
	require.NotEmpty(t, prompt)
	assert.Contains(t, string(readme), prompt, "internal/skillinstall/startup_prompt.txt must stay in sync with README.md")
}
