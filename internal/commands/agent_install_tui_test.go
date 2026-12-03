package commands

import (
	"bytes"
	"io"
	"os"
	"path/filepath"
	"strings"
	"testing"
	"testing/iotest"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

func TestInteractiveAgentInstall(t *testing.T) {
	for _, tc := range []struct {
		name, input, wantError     string
		preview, install, modified bool
	}{
		{name: "select detected and undetected", input: "1,2,1\ny\n", preview: true, install: true},
		{name: "cancel selection", input: "\n"},
		{name: "cancel preview", input: "1,2\n\n", preview: true},
		{name: "decline preview", input: "1,2\nn\n", preview: true},
		{name: "closed input before selection"},
		{name: "closed input before confirmation", input: "1,2\n", preview: true},
		{name: "invalid selection", input: "1,0\ny\n", wantError: "invalid harness number"},
		{name: "modified managed skill", input: "1,2\ny\n", modified: true, wantError: "has changed"},
	} {
		t.Run(tc.name, func(t *testing.T) {
			root := t.TempDir()
			t.Setenv("HOME", root)
			t.Setenv("USERPROFILE", root)
			t.Setenv("XDG_CONFIG_HOME", filepath.Join(root, "config"))
			t.Setenv("CODEX_HOME", filepath.Join(root, "codex"))
			t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(root, "claude"))
			codex, err := agentInstallationFor("codex")
			require.NoError(t, err)
			claude, err := agentInstallationFor("claude")
			require.NoError(t, err)
			require.NoError(t, os.MkdirAll(filepath.Dir(codex.InstructionsPath), 0o755))
			if tc.modified {
				require.NoError(t, installAgentGuidance(codex))
				require.NoError(t, recordAgentInstallation(codex))
				require.NoError(t, os.WriteFile(codex.SkillPath, []byte("local edits"), 0o644))
			}

			cmd := newAgentInstallCmd()
			var output bytes.Buffer
			cmd.SetOut(&output)
			err = runInteractiveAgentInstall(cmd, strings.NewReader(tc.input))
			if tc.wantError == "" {
				require.NoError(t, err)
			} else {
				require.ErrorContains(t, err, tc.wantError)
			}
			assert.Contains(t, output.String(), "1) Codex (detected)")
			assert.Contains(t, output.String(), "2) Claude Code (supported)")
			for _, target := range []agentInstallation{codex, claude} {
				if tc.preview {
					assert.Contains(t, output.String(), target.SkillPath)
					assert.Contains(t, output.String(), target.InstructionsPath)
				}
				if tc.install || (tc.modified && target.ID == "codex") {
					assert.FileExists(t, target.SkillPath)
				} else {
					assert.NoFileExists(t, target.SkillPath)
					assert.NoFileExists(t, target.InstructionsPath)
				}
			}
			if !tc.install && !tc.modified {
				path, err := agentOwnershipPath()
				require.NoError(t, err)
				assert.NoFileExists(t, path)
			}
			if tc.modified {
				content, err := os.ReadFile(codex.SkillPath)
				require.NoError(t, err)
				assert.Equal(t, "local edits", string(content))
			}
		})
	}
}

func TestInteractiveAgentInstallReportsTerminalFailures(t *testing.T) {
	t.Setenv("HOME", t.TempDir())
	t.Setenv("USERPROFILE", t.TempDir())
	t.Setenv("XDG_CONFIG_HOME", t.TempDir())
	t.Setenv("CODEX_HOME", filepath.Join(t.TempDir(), "codex"))
	for _, tc := range []struct {
		name   string
		input  string
		failAt int
	}{
		{"heading", "", 1},
		{"option", "", 2},
		{"selection prompt", "", 2 + len(supportedAgentIDs())},
		{"cancel message", "\n", 3 + len(supportedAgentIDs())},
		{"apply prompt", "1\n", 6 + len(supportedAgentIDs())},
	} {
		t.Run(tc.name, func(t *testing.T) {
			cmd := newAgentInstallCmd()
			cmd.SetOut(&failOnWriteNumber{failAt: tc.failAt})
			require.ErrorContains(t, runInteractiveAgentInstall(cmd, strings.NewReader(tc.input)), "writer failed")
		})
	}
	for _, input := range []string{"", "1\n"} {
		cmd := newAgentInstallCmd()
		cmd.SetOut(io.Discard)
		reader := io.MultiReader(strings.NewReader(input), iotest.ErrReader(io.ErrUnexpectedEOF))
		require.ErrorIs(t, runInteractiveAgentInstall(cmd, reader), io.ErrUnexpectedEOF)
	}
}

func TestInteractiveAgentInstallReportsMissingHome(t *testing.T) {
	t.Setenv("HOME", "")
	t.Setenv("USERPROFILE", "")
	t.Setenv("CODEX_HOME", "")
	cmd := newAgentInstallCmd()
	cmd.SetOut(io.Discard)
	require.Error(t, runInteractiveAgentInstall(cmd, strings.NewReader("1\ny\n")))
}

func TestInteractiveInstallRejectsMalformedGuidanceBeforePreviewOrWrites(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("CODEX_HOME", filepath.Join(home, "codex"))
	t.Setenv("CLAUDE_CONFIG_DIR", filepath.Join(home, "claude"))
	claude, err := agentInstallationFor("claude")
	require.NoError(t, err)
	require.NoError(t, os.MkdirAll(filepath.Dir(claude.InstructionsPath), 0o755))
	malformed := []byte("<!-- gha:begin -->")
	require.NoError(t, os.WriteFile(claude.InstructionsPath, malformed, 0o644))
	cmd := newAgentInstallCmd()
	var output bytes.Buffer
	cmd.SetOut(&output)
	require.ErrorContains(t, runInteractiveAgentInstall(cmd, strings.NewReader("1,2\ny\n")), "update Claude Code guidance")
	assert.NotContains(t, output.String(), "Apply these changes?")
	assert.NotContains(t, output.String(), "Would install")
	codex, err := agentInstallationFor("codex")
	require.NoError(t, err)
	assert.NoFileExists(t, codex.SkillPath)
	assert.NoFileExists(t, codex.InstructionsPath)
	assert.NoFileExists(t, claude.SkillPath)
	path, err := agentOwnershipPath()
	require.NoError(t, err)
	assert.NoFileExists(t, path)
	content, err := os.ReadFile(claude.InstructionsPath)
	require.NoError(t, err)
	assert.Equal(t, malformed, content)
}

func TestInteractiveInstallContinuesWhenHermesDetectionFails(t *testing.T) {
	home := t.TempDir()
	t.Setenv("HOME", home)
	t.Setenv("XDG_CONFIG_HOME", filepath.Join(home, "config"))
	t.Setenv("CODEX_HOME", filepath.Join(home, "codex"))
	loop := filepath.Join(home, "loop")
	require.NoError(t, os.Symlink(loop, loop))
	t.Setenv("HERMES_HOME", loop)
	require.NoError(t, os.MkdirAll(os.Getenv("CODEX_HOME"), 0o755))
	cmd := newAgentInstallCmd()
	var output bytes.Buffer
	cmd.SetOut(&output)
	require.NoError(t, runInteractiveAgentInstall(cmd, strings.NewReader("1\ny\n")))
	assert.Contains(t, output.String(), "Codex (detected)")
	assert.Contains(t, output.String(), "Hermes Agent (detection unavailable)")
	assert.Contains(t, output.String(), "Installed gha skill and guidance for Codex.")
	_, err := detectedOrSelectedAgentInstallations("")
	assert.ErrorContains(t, err, "detect Hermes Agent configuration")
}
