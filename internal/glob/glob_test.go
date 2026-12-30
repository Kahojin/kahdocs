package glob

import "testing"

func TestMatch(t *testing.T) {
	cases := []struct {
		pattern, path string
		want          bool
	}{
		{"backend/payouts/**", "backend/payouts/a/b.py", true},
		{"backend/payouts/**", "backend/payoutsx/a.py", false},
		{"**/*.svg", "a/b/c.svg", true},
		{"**/*.svg", "c.svg", true},
		{"src/*.go", "src/a/b.go", false},
		{"src/{a,b}/*.go", "src/b/x.go", true},
		{".claude/**", ".claude/rules/khd-x.md", true},
		{"file?.txt", "file1.txt", true},
		{"[ab].txt", "c.txt", false},
		{"**", "anything/at/all", true},
	}
	for _, c := range cases {
		if got := Match(c.pattern, c.path); got != c.want {
			t.Errorf("Match(%q, %q) = %v", c.pattern, c.path, got)
		}
	}
}
