package version

import "strings"

type SemCommit struct {
	T   int
	Msg string
}

var semKeys = []string{"BREAKING CHANGE:", "feat:", "fix:"}

func Parse(msg string) SemCommit {
	for i, k := range semKeys {
		if s := strings.Split(msg, k); len(s) > 1 {
			return SemCommit{T: i, Msg: strings.TrimSpace(s[1])}
		}
	}
	return SemCommit{T: -1, Msg: msg}
}
