package main

import (
	"os"
	"os/exec"
	"path/filepath"

	"github.com/briannoyama/semantic-commit/log"
)

func Exec(cmd string, args ...string) string {
	execCmd := exec.Command(cmd, args...)
	out, err := execCmd.Output()
	log.PanicOn(err, "%s failed: %v", execCmd.String(), err)
	return string(out)
}

func main() {
	if len(os.Args) == 2 && os.Args[1] == "install" {
		path := Exec("go", "env", "GOPATH")
		// Get rid of newline at end of path
		path = filepath.Join(path[:len(path)-1], "bin")
		Exec("cp", filepath.Join(path, "semantic-commitmsg"), ".git/commitmsg")
		Exec("cp", filepath.Join(path, "semantic-postcommit"), ".git/postcommit")
	} else {
		print("\n  usage: semantic-commit [install] \n\n",
			"When used with the install option, installs\n",
			"semantic commitmsg + postcommit git hooks.\n\n")
	}
}
