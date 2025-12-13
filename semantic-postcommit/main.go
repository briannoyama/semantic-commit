package main

import (
	"bytes"
	"fmt"
	"os/exec"

	"github.com/briannoyama/semantic-commit/git"
	"github.com/briannoyama/semantic-commit/version"
)

func main() {
	git.Check()
	// Add Changelog change to the prior commit.
	status := git.ExecOrFail("status", "--short")
	if !bytes.Contains(status, []byte(git.CHANGELOG)) {
		// This commit did not update the changelog, ie. not semantic.
		return
	}

	git.ExecOrFail("commit", "--amend", "--no-verify")
	changelog, msg := git.GetLastChange()
	lastV := git.LastTag()

	v := version.New(msg)
	if v != lastV {
		git.ExecOrFail("tag", fmt.Sprintf("v%s", v.String()))
	}

	current := v.Branch()
	if v.IsPatchFor(lastV) {
		v.Increment(version.Parse("feat: "))
		next := v.Branch()
		msg := git.ExecOrFail("log", "-1", "--pretty=%B")

		if len(git.ExecOrFail("branch", "--list", next)) > 0 {
			fmt.Printf("Attempting to apply patch to %s\n", next)
			// check that it can be checked out
			git.ExecOrFail("checkout", next)
			git.ExecOrFail("checkout", current)
			// next branch exists, create temporary branch
			git.ExecOrFail("checkout", "-b", "__patch")
			git.ExecOrFail("reset", "--soft", "HEAD~1")
			// reset the changelog
			git.ExecOrFail("checkout", "HEAD", "--", changelog)
			git.ExecOrFail("stash", "-S")
			git.ExecOrFail("checkout", next)
			git.ExecOrFail("branch", "-D", "__patch")
			if exec.Command("git", "stash", "pop", "--index").Run() == nil {
				git.ExecOrFail("commit", "-m", string(msg))
			} else {
				print("CONFLICT: Unable to automatically apply patch.\n")
				fmt.Printf("  (use \"git commit -m '%s'\" after fixing)", string(msg))
			}
		}
	}
}
