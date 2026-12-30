// Package glob matches slash paths against globs with `**`, `*`, `?`, classes and brace groups,
// with the same meaning as git `:(glob)` pathspecs.
package glob

import (
	"regexp"
	"strings"
	"sync"

	"github.com/kahojin/kahdocs/internal/gitx"
)

var (
	mu    sync.Mutex
	cache = map[string]*regexp.Regexp{}
)

func compile(pattern string) *regexp.Regexp {
	mu.Lock()
	defer mu.Unlock()
	if r, ok := cache[pattern]; ok {
		return r
	}
	var b strings.Builder
	b.WriteString("^")
	for i := 0; i < len(pattern); i++ {
		c := pattern[i]
		switch {
		case strings.HasPrefix(pattern[i:], "**/"):
			b.WriteString("(?:.*/)?")
			i += 2
		case strings.HasPrefix(pattern[i:], "**"):
			b.WriteString(".*")
			i++
		case c == '*':
			b.WriteString("[^/]*")
		case c == '?':
			b.WriteString("[^/]")
		case c == '[':
			end := strings.IndexByte(pattern[i+1:], ']')
			if end < 0 {
				b.WriteString(`\[`)
				continue
			}
			class := pattern[i+1 : i+1+end]
			if strings.HasPrefix(class, "!") {
				class = "^" + class[1:]
			}
			b.WriteString("[" + class + "]")
			i += end + 1
		default:
			b.WriteString(regexp.QuoteMeta(string(c)))
		}
	}
	b.WriteString("$")
	r, err := regexp.Compile(b.String())
	if err != nil {
		r = regexp.MustCompile("^" + regexp.QuoteMeta(pattern) + "$")
	}
	cache[pattern] = r
	return r
}

// Match reports whether path matches pattern (brace groups expanded).
func Match(pattern, path string) bool {
	for _, p := range gitx.ExpandBraces(pattern) {
		if compile(p).MatchString(path) {
			return true
		}
	}
	return false
}

// Any reports whether path matches one of the patterns.
func Any(patterns []string, path string) bool {
	for _, p := range patterns {
		if Match(p, path) {
			return true
		}
	}
	return false
}
