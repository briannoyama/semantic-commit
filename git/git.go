package git

import (
	"bytes"
	"fmt"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"strings"

	"github.com/briannoyama/semantic-commit/log"
	"github.com/briannoyama/semantic-commit/version"
)

const CHANGELOG = "CHANGELOG.md"

func Exec(args ...string) ([]byte, error) {
	cmd := exec.Command("git", args...)
	print(cmd.String(), "\n")
	return cmd.Output()
}

func ExecOrFail(args ...string) []byte {
	output, err := Exec(args...)
	log.PanicOn(err, "failed to run git %s, %s, %v", strings.Join(args, " "), string(output), err)
	return output
}

func Check() {
	out := ExecOrFail("--version")
	if !version.New(out).Satisfies("2.22.1") {
		panic("incompatible git version (must fulfill 2.22.1)")
	}
}

func LastTag() version.Version {
	out, err := Exec("describe", "--tags", "--abbrev=0")
	if err != nil {
		print("  no tag found\n")
	}
	return version.New(out)
}

func Branch() string {
	branch := ExecOrFail("branch", "--show-current")
	// Remove newline at end
	return string(branch[:len(branch)-1])
}

func GetChangeLog() (string, []byte) {
	out, _ := Exec("rev-parse", "--show-toplevel")
	// Remove newline at end of out.
	path := filepath.Join(string(out[:len(out)-1]), CHANGELOG)

	contents, err := os.ReadFile(path)
	if err == nil {
		split := bytes.SplitAfterN(contents, []byte("\n\n"), 2)
		if len(split) == 2 {
			contents = split[1]
		} else {
			contents = []byte{}
		}
	}

	return path, contents
}

func GetLastChange() (string, []byte) {
	path, contents := GetChangeLog()
	return path, bytes.SplitAfterN(contents, []byte("\n"), 2)[0]
}

func AddChange(v version.Version, s version.SemCommit) {
	print("Updating change")
	path, contents := GetChangeLog()

	file, err := os.Create(path)
	log.PanicOn(err, "unable to truncate change log file: %v", err)

	if s.T == version.Major {
		_, err = io.WriteString(file, fmt.Sprintf("# CHANGELOG \n## v%d \n\n", v.Id[version.Major]))
		log.PanicOn(err, "unable to write to change log file: %v", err)
	} else {
		_, err = io.WriteString(file, "# CHANGELOG \n\n")
		log.PanicOn(err, "unable to write to change log file: %v", err)
	}

	_, err = io.WriteString(file, fmt.Sprintf("%*s *%s* %s", s.T*2, "-", v.String(), s.Msg))
	log.PanicOn(err, "unable to write to change log file: %v", err)

	if s.T == version.Major {
		_, err = io.WriteString(file, fmt.Sprintf("\n## v%d \n\n", v.Id[version.Major]-1))
		log.PanicOn(err, "unable to write to change log file: %v", err)
	}

	_, err = file.Write(contents)
	log.PanicOn(err, "unable to write to change log file: %v", err)
	log.PanicOn(file.Close(), "unable to close change log file")

	ExecOrFail("add", path)
}
