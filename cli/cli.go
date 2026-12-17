// Package cli is the havamal command line.
package cli

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"io/fs"
	"os"
	"path/filepath"
	"time"

	"github.com/ouroboric-dev/havamal"
)

// Exit codes: 0 done, 1 the check found a problem, 2 the command was refused.
const (
	ExitDone    = 0
	ExitFailed  = 1
	ExitRefused = 2
)

// Run runs a havamal command and returns its exit code.
func Run(args []string, out, errOut io.Writer) int {
	if len(args) == 0 {
		fmt.Fprintln(errOut, "usage: havamal check [dir] | vendor ... | lock ... | eval ...")
		return ExitRefused
	}
	switch args[0] {
	case "check":
		return check(args[1:], out, errOut)
	case "vendor":
		return vendor(args[1:], out, errOut)
	case "lock":
		return lock(args[1:], out, errOut)
	case "eval":
		return evalCmd(args[1:], out, errOut)
	}
	fmt.Fprintf(errOut, "havamal: unknown command %q\n", args[0])
	return ExitRefused
}

// check verifies the library in dir (default: the current directory) against its lock.
func check(args []string, out, errOut io.Writer) int {
	if len(args) > 1 {
		fmt.Fprintln(errOut, "usage: havamal check [dir]")
		return ExitRefused
	}
	dir := "."
	if len(args) == 1 {
		dir = args[0]
	}
	return report(os.DirFS(dir), out, errOut)
}

// report prints the drift of the library in fsys, and returns ExitFailed when there is any.
func report(fsys fs.FS, out, errOut io.Writer) int {
	drift, err := havamal.Verify(fsys)
	if err == nil && len(drift) == 0 { // the evals are checked only on a library that has not drifted
		drift, err = havamal.CheckEvals(fsys)
	}
	if err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitRefused
	}
	for _, d := range drift {
		fmt.Fprintf(out, "DRIFT %s\n", d)
	}
	if len(drift) > 0 {
		return ExitFailed
	}
	fmt.Fprintln(out, "OK    the library is as locked")
	return ExitDone
}

// vendor copies one skill from an upstream commit into the library in the current directory (or
// -dir) and locks it. The result is a diff for a person to review.
func vendor(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("vendor", flag.ContinueOnError)
	fs.SetOutput(errOut)
	var o havamal.VendorOptions
	fs.StringVar(&o.Dir, "dir", ".", "the library: holds skills/ and skills.lock")
	fs.StringVar(&o.Name, "name", "", "the skill's name (its folder's name)")
	fs.StringVar(&o.Repo, "repo", "", "the upstream's public https URL")
	fs.StringVar(&o.Commit, "commit", "", "the full commit hash")
	fs.StringVar(&o.Path, "path", "", "the skill's folder in the upstream")
	fs.StringVar(&o.Licence, "licence", "", "the skill's SPDX licence id")
	fs.BoolVar(&o.Update, "update", false, "replace a skill that is already vendored")
	if err := fs.Parse(args); err != nil || fs.NArg() != 0 {
		return ExitRefused
	}
	if err := havamal.Vendor(context.Background(), o); err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitFailed
	}
	fmt.Fprintf(out, "vendored %s at %.12s; review the diff, then open a pull request\n", o.Name, o.Commit)
	return ExitDone
}

// lock records one of our own skills in skills.lock, after a person wrote or changed it.
func lock(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("lock", flag.ContinueOnError)
	fs.SetOutput(errOut)
	dir := fs.String("dir", ".", "the library: holds skills/ and skills.lock")
	licence := fs.String("licence", "", "the skill's SPDX licence id")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		fmt.Fprintln(errOut, "usage: havamal lock [-dir d] -licence <spdx> <skill>")
		return ExitRefused
	}
	if err := havamal.Relock(*dir, fs.Arg(0), *licence); err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitFailed
	}
	fmt.Fprintf(out, "locked %s; review the diff, run its eval, then open a pull request\n", fs.Arg(0))
	return ExitDone
}

// evalCmd runs the eval of one of our own skills with the claude command, writes eval-result.json beside it and locks
// the result (the lock pins every file of the skill). A person reviews the diff, as with any change to a skill. It
// spends the model's time: each task runs Runs times in each arm.
func evalCmd(args []string, out, errOut io.Writer) int {
	fs := flag.NewFlagSet("eval", flag.ContinueOnError)
	fs.SetOutput(errOut)
	dir := fs.String("dir", ".", "the library: holds skills/ and skills.lock")
	bin := fs.String("claude", "claude", "the claude command")
	model := fs.String("model", "", "the model every trial uses; recorded in the result")
	timeout := fs.Duration("timeout", 10*time.Minute, "the limit for one trial")
	if err := fs.Parse(args); err != nil || fs.NArg() != 1 {
		fmt.Fprintln(errOut, "usage: havamal eval [-dir d] [-claude cmd] [-model m] [-timeout d] <skill>")
		return ExitRefused
	}
	name := fs.Arg(0)
	lib, err := havamal.Open(os.DirFS(*dir))
	if err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitRefused
	}
	skill, err := lib.Get(name)
	if err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitRefused
	}
	if !skill.Entry.Own {
		fmt.Fprintf(errOut, "havamal: skill %s is vendored; only our own skills have an eval\n", name)
		return ExitRefused
	}
	raw, err := os.ReadFile(filepath.Join(*dir, havamal.SkillsDir, name, havamal.EvalFile))
	if err != nil {
		fmt.Fprintf(errOut, "havamal: skill %s has no %s: write one first\n", name, havamal.EvalFile)
		return ExitRefused
	}
	ev, err := havamal.ParseEval(raw)
	if err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitRefused
	}
	agent := havamal.ClaudeAgent{Bin: *bin, Model: *model, Timeout: *timeout}
	res, err := havamal.RunEval(context.Background(), skill, ev, agent, *model, time.Now().UTC().Format("2006-01-02"))
	if err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitFailed
	}
	b, err := json.MarshalIndent(res, "", "  ")
	if err == nil {
		err = os.WriteFile(filepath.Join(*dir, havamal.SkillsDir, name, havamal.ResultFile), append(b, '\n'), 0o644)
	}
	if err == nil {
		err = havamal.Relock(*dir, name, "")
	}
	if err != nil {
		fmt.Fprintf(errOut, "havamal: %v\n", err)
		return ExitFailed
	}
	fmt.Fprintf(out, "%s: gain %.2f (with the skill %d of %d, without it %d of %d); the eval asks for %.2f: ",
		name, res.Gain, res.Treatment.Passed, res.Treatment.Total, res.Control.Passed, res.Control.Total, res.MinGain)
	if res.Passed {
		fmt.Fprintln(out, "passed; review the diff, then open a pull request")
		return ExitDone
	}
	fmt.Fprintln(out, "NOT passed: the skill does not show it helps")
	return ExitFailed
}
