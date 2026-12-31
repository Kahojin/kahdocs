// Package version holds the engine version and checks project version constraints.
package version

import (
	"fmt"
	"strconv"
	"strings"
)

// Version of the kd binary, set at release build time
// (-ldflags "-X github.com/kahojin/kahdocs/internal/version.Version=0.4.0").
// Pre-release suffixes ("-dev") are ignored by constraints.
var Version = "0.4.1-dev"

// Release returns the version without its pre-release or build suffix ("0.4.0-dev" -> "0.4.0").
func Release() string {
	v := strings.TrimPrefix(Version, "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	return v
}

// Parse returns the numeric parts of a version ("0.4.0-dev" -> [0 4 0]).
func Parse(v string) ([]int, error) {
	v = strings.TrimPrefix(strings.TrimSpace(v), "v")
	if i := strings.IndexAny(v, "-+"); i >= 0 {
		v = v[:i]
	}
	if v == "" {
		return nil, fmt.Errorf("empty version")
	}
	var out []int
	for _, p := range strings.Split(v, ".") {
		n, err := strconv.Atoi(p)
		if err != nil {
			return nil, fmt.Errorf("invalid version %q", v)
		}
		out = append(out, n)
	}
	return out, nil
}

// Compare returns -1, 0 or 1; missing parts count as 0.
func Compare(a, b []int) int {
	for i := 0; i < len(a) || i < len(b); i++ {
		var x, y int
		if i < len(a) {
			x = a[i]
		}
		if i < len(b) {
			y = b[i]
		}
		if x != y {
			if x < y {
				return -1
			}
			return 1
		}
	}
	return 0
}

// Satisfies reports whether version v matches a constraint such as ">=0.4,<0.5".
// Supported operators: >=, <=, >, <, =, == (comma-separated, all must hold).
func Satisfies(v, constraint string) (bool, error) {
	cur, err := Parse(v)
	if err != nil {
		return false, err
	}
	for _, part := range strings.Split(constraint, ",") {
		part = strings.TrimSpace(part)
		if part == "" {
			continue
		}
		op := ""
		for _, candidate := range []string{">=", "<=", "==", ">", "<", "="} {
			if strings.HasPrefix(part, candidate) {
				op = candidate
				break
			}
		}
		want, err := Parse(part[len(op):])
		if err != nil {
			return false, fmt.Errorf("constraint %q: %w", constraint, err)
		}
		c := Compare(cur, want)
		ok := false
		switch op {
		case ">=":
			ok = c >= 0
		case "<=":
			ok = c <= 0
		case ">":
			ok = c > 0
		case "<":
			ok = c < 0
		default:
			ok = c == 0
		}
		if !ok {
			return false, nil
		}
	}
	return true, nil
}
