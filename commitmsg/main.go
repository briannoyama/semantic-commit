package main

import (
	"os"

	"github.com/briannoyama/semantic-commit/git"
	"github.com/briannoyama/semantic-commit/log"
	"github.com/briannoyama/semantic-commit/version"
)

func main() {
	git.Check()

	if len(os.Args) == 1 {
		panic("semantic-commit expects one argument")
	}
	msg, err := os.ReadFile(string(os.Args[1]))
	log.PanicOn(err, "unable to read commit message")

	v := git.LastTag()
	s := version.Parse(string(msg))
	if v.Increment(s) {
		if v.Branch() != git.Branch() {
			git.ExecOrFail("checkout", "-b", v.Branch())
		}
		git.AddChange(v, s)
	}
}
