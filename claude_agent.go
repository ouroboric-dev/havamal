package havamal

import (
	"bytes"
	"context"
	"fmt"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"time"
)

// ClaudeAgent runs eval trials with the claude command (Claude Code) in print mode: one process for each trial, in the
// trial's own folder. A trial of the treatment arm has the skill in the folder's .claude/skills, where a project skill is
// found; a trial of the control arm has nothing there. Only the project's settings load (--setting-sources project) and
// no MCP server, so nothing of the operator's own setup reaches a trial and the two arms differ by the skill alone.
type ClaudeAgent struct {
	Bin     string        // the command; "claude" when empty
	Model   string        // passed as --model; the command's own default when empty
	Timeout time.Duration // for one trial; 10 minutes when zero
}

// Run runs one trial and returns what the agent said. A command that fails to run, or exits with an error, is an error,
// not a failed answer: it carries the command's own words.
func (a ClaudeAgent) Run(ctx context.Context, t Trial) (string, error) {
	if t.Skill != nil {
		dir := filepath.Join(t.Workdir, ".claude", "skills", t.Skill.Name)
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return "", err
		}
		text := fmt.Sprintf("---\nname: %s\ndescription: %s\n---\n%s", t.Skill.Name, oneLine(t.Skill.Description), t.Skill.Body)
		if err := os.WriteFile(filepath.Join(dir, "SKILL.md"), []byte(text), 0o644); err != nil {
			return "", err
		}
	}
	timeout := a.Timeout
	if timeout == 0 {
		timeout = 10 * time.Minute
	}
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	bin := a.Bin
	if bin == "" {
		bin = "claude"
	}
	args := []string{"-p", t.Task.Prompt, "--setting-sources", "project", "--strict-mcp-config", "--no-session-persistence",
		"--permission-mode", "acceptEdits", "--output-format", "text"}
	if a.Model != "" {
		args = append(args, "--model", a.Model)
	}
	cmd := exec.CommandContext(ctx, bin, args...)
	cmd.Dir = t.Workdir
	var out, errOut bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errOut
	if err := cmd.Run(); err != nil {
		return "", fmt.Errorf("%s: %w: %s", bin, err, strings.TrimSpace(errOut.String()+out.String()))
	}
	return out.String(), nil
}

// oneLine folds a description onto one line, as a front matter value.
func oneLine(s string) string { return strings.Join(strings.Fields(s), " ") }
