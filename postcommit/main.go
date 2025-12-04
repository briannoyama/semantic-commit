package main

import (
	"fmt"
	"os/exec"

	"github.com/briannoyama/semantic-commit/git"
	"github.com/briannoyama/semantic-commit/version"
)

func main() {
	git.Check()
	// Add Changelog change to the prior commit.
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
		sha := git.ExecOrFail("rev-parse", " --short", "HEAD")
		msg := git.ExecOrFail("log", "-1", "--pretty=%B")

		if exec.Command("git", "checkout", branch) == nil {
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
