package havamal

import (
	"context"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

// fakeClaude writes a script that stands in for the claude command: it records its arguments in args.txt of its working
// directory, says "skilled" when the trial's folder holds the skill and "plain" when not, and writes out.txt the same.
func fakeClaude(t *testing.T) string {
	t.Helper()
	bin := filepath.Join(t.TempDir(), "claude")
	script := `#!/bin/sh
printf '%s\n' "$@" > args.txt
if [ -f .claude/skills/demo/SKILL.md ]; then echo skilled > out.txt; echo skilled; else echo plain > out.txt; echo plain; fi
`
	if err := os.WriteFile(bin, []byte(script), 0o755); err != nil {
		t.Fatal(err)
	}
	return bin
}

func demoSkill() Loaded {
	return Loaded{Skill: Skill{Name: "demo", Description: "Does the demo.", Body: "Do it well.\n"}}
}

func TestTheClaudeAgentPutsTheSkillInTheTrialsFolderOnlyForTheTreatmentArm(t *testing.T) {
	agent := ClaudeAgent{Bin: fakeClaude(t), Model: "claude-test"}
	for _, with := range []bool{false, true} {
		dir := t.TempDir()
		tr := Trial{Task: EvalTask{ID: "a", Prompt: "Do the task."}, Workdir: dir}
		want := "plain"
		if with {
			s := demoSkill()
			tr.Skill = &s
			want = "skilled"
		}
		out, err := agent.Run(context.Background(), tr)
		if err != nil || strings.TrimSpace(out) != want {
			t.Fatalf("with=%v: output %q, err %v; want %q", with, out, err, want)
		}
		if got, _ := os.ReadFile(filepath.Join(dir, "out.txt")); strings.TrimSpace(string(got)) != want {
			t.Errorf("with=%v: out.txt = %q", with, got)
		}
		if with {
			text, err := os.ReadFile(filepath.Join(dir, ".claude", "skills", "demo", "SKILL.md"))
			if err != nil || !strings.Contains(string(text), "name: demo") || !strings.Contains(string(text), "Do it well.") {
				t.Errorf("the skill file = %q, %v", text, err)
			}
		}
	}
}

func TestTheClaudeAgentRunsOnlyTheProjectsSettingsAndTheGivenModel(t *testing.T) {
	dir := t.TempDir()
	agent := ClaudeAgent{Bin: fakeClaude(t), Model: "claude-test"}
	if _, err := agent.Run(context.Background(), Trial{Task: EvalTask{ID: "a", Prompt: "Do the task."}, Workdir: dir}); err != nil {
		t.Fatal(err)
	}
	raw, _ := os.ReadFile(filepath.Join(dir, "args.txt"))
	args := strings.Split(strings.TrimSpace(string(raw)), "\n")
	for _, want := range []string{"-p", "Do the task.", "--model", "claude-test", "--setting-sources", "project", "--strict-mcp-config", "--no-session-persistence"} {
		found := false
		for _, a := range args {
			found = found || a == want
		}
		if !found {
			t.Errorf("the arguments %v lack %q", args, want)
		}
	}
}

func TestTheClaudeAgentTakesAFailureToRunAsAnErrorNotAFailedAnswer(t *testing.T) {
	bin := filepath.Join(t.TempDir(), "claude")
	if err := os.WriteFile(bin, []byte("#!/bin/sh\necho 'quota' >&2\nexit 3\n"), 0o755); err != nil {
		t.Fatal(err)
	}
	_, err := ClaudeAgent{Bin: bin, Model: "m"}.Run(context.Background(), Trial{Task: EvalTask{ID: "a", Prompt: "x"}, Workdir: t.TempDir()})
	if err == nil || !strings.Contains(err.Error(), "quota") {
		t.Errorf("err = %v; want the command's own words", err)
	}
}
