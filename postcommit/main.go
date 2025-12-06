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

	if v.IsPatchFor(lastV) {
		v.Increment(version.Parse("feat: "))
		branch := v.Branch()
		sha := git.ExecOrFail("log", "-1", "--pretty=%H")
		msg := git.ExecOrFail("log", "-1", "--pretty=%B")

		if exec.Command("git", "checkout", branch).Run() == nil {
			fmt.Printf("Apply changes to %s? (y/n)", branch)
			response := ""
			_, err := fmt.Scanln(&response)
			if err == nil && response == "y" {
				git.ExecOrFail("git", "cherrypick", " --no-commit", string(sha))
				git.ExecOrFail("reset", "--hard", "HEAD", changelog)
				git.ExecOrFail("commit", "-m", string(msg))
			}
		}
	}
}
