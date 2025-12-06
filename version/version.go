package version

import (
	"fmt"
	"regexp"
	"strconv"
)

var vRegex = regexp.MustCompile(`[\D]*([\d]+)\.([\d]+)\.([\d]+)-?.*`)

const Undefined = -1

const (
	Major = iota
	Minor
	Patch
)

type Version struct {
	Id [3]int
}

func New(v []byte) Version {
	versions := [3]int{}

	subM := vRegex.FindSubmatch(v)
	if subM == nil {
		return Version{Id: [3]int{-1, 0, 0}}
	}

	for i, b := range subM[1:] {
		versions[i], _ = strconv.Atoi(string(b))
	}
	return Version{Id: versions}
}

func (v Version) Satisfies(other string) bool {
	o := New([]byte(other))
	return v.Id[Major] == o.Id[Major] &&
		(v.Id[Minor] > o.Id[Minor] ||
			(v.Id[Minor] == o.Id[Minor] && v.Id[Patch] > o.Id[Patch]))
}

func (v *Version) Increment(s SemCommit) bool {
	if v.Id[Major] == -1 {
		v.Id[Major] = 0
		return true
	}
	if s.T != -1 {
		v.Id[s.T] += 1
		// Clear out remaining version numbers
		for i := s.T + 1; i < len(v.Id); i++ {
			v.Id[i] = 0
		}
		return true
	}

	return false
}

func (v *Version) IsPatchFor(lastV Version) bool {
	return v.Id[Major] == lastV.Id[Major] && v.Id[Minor] == lastV.Id[Minor] && v.Id[Patch] == lastV.Id[Patch]+1
}

func (v *Version) Branch() string {
	return fmt.Sprintf("v%d.%d", v.Id[Major], v.Id[Minor])
}

func (v *Version) String() string {
	return fmt.Sprintf("%d.%d.%d", v.Id[Major], v.Id[Minor], v.Id[Patch])
}
