// Package markers parses section markers:  <prefix><key> <id>… [<date_prefix><stamp>]
// (inline, or wrapped in an HTML comment), and locates fenced code blocks.
package markers

import (
	"fmt"
	"regexp"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/frontmatter"
)

var commentRx = regexp.MustCompile(`^\s*<!--\s*(.*?)\s*-->\s*$`)

// Marker is a parsed section marker. Date is "" until `kd spec record` stamps it.
type Marker struct {
	Key  string
	IDs  []string
	Date string
	Line int
}

// FencedLines returns the indexes of lines inside or delimiting fenced code blocks.
// A fence closes on the same character repeated at least as many times as the opening.
func FencedLines(lines []string) map[int]bool {
	out := map[int]bool{}
	inside := false
	var fenceChar byte
	fenceLen := 0
	for i, line := range lines {
		t := strings.TrimLeft(line, " \t")
		n, ch := fenceRun(t)
		if n >= 3 {
			if !inside {
				inside, fenceChar, fenceLen = true, ch, n
				out[i] = true
				continue
			}
			if ch == fenceChar && n >= fenceLen && strings.TrimSpace(t[n:]) == "" {
				inside = false
				out[i] = true
				continue
			}
		}
		if inside {
			out[i] = true
		}
	}
	return out
}

func fenceRun(s string) (int, byte) {
	if s == "" || (s[0] != '`' && s[0] != '~') {
		return 0, 0
	}
	ch := s[0]
	n := 0
	for n < len(s) && s[n] == ch {
		n++
	}
	return n, ch
}

// Render writes a marker line. An empty stamp leaves the date out.
func Render(cfg *config.Config, key string, ids []string, stamp string) string {
	parts := append([]string{cfg.Marker.Prefix + key}, ids...)
	if stamp != "" {
		parts = append(parts, cfg.Marker.DatePrefix+stamp)
	}
	body := strings.Join(parts, " ")
	if cfg.Marker.Style == "comment" {
		return "<!-- " + body + " -->"
	}
	return body
}

// Parse reads markers from line `start` on, outside fenced blocks.
func Parse(cfg *config.Config, lines []string, start int) ([]Marker, []frontmatter.Issue) {
	m := cfg.Marker
	skip := FencedLines(lines)
	var found []Marker
	var issues []frontmatter.Issue
	seen := map[string]int{}
	for i := start; i < len(lines); i++ {
		if skip[i] || !strings.Contains(lines[i], m.Prefix) {
			continue
		}
		raw := strings.TrimSpace(lines[i])
		content := raw
		cm := commentRx.FindStringSubmatch(raw)
		if cm != nil {
			content = cm[1]
		}
		if !strings.HasPrefix(content, m.Prefix) {
			continue // prefix mentioned in prose
		}
		if (m.Style == "comment") != (cm != nil) {
			issues = append(issues, frontmatter.Issue{Line: i, Msg: fmt.Sprintf("marker must use the '%s' style", m.Style)})
			continue
		}
		tokens := strings.Fields(content[len(m.Prefix):])
		if len(tokens) == 0 {
			issues = append(issues, frontmatter.Issue{Line: i, Msg: "marker without key: " + raw})
			continue
		}
		mk := Marker{Key: tokens[0], Line: i}
		rest := tokens[1:]
		if n := len(rest); n > 0 && strings.HasPrefix(rest[n-1], m.DatePrefix) {
			mk.Date = rest[n-1][len(m.DatePrefix):]
			rest = rest[:n-1]
			if _, err := cfg.ParseStamp(mk.Date); err != nil {
				issues = append(issues, frontmatter.Issue{Line: i, Msg: fmt.Sprintf("invalid marker date: %s", err)})
				continue
			}
		}
		if !cfg.Rx.MarkerKey.MatchString(mk.Key) {
			issues = append(issues, frontmatter.Issue{Line: i, Msg: "invalid marker key: " + mk.Key})
			continue
		}
		var bad []string
		dup := map[string]bool{}
		for _, id := range rest {
			if !cfg.Rx.DecisionID.MatchString(id) {
				bad = append(bad, id)
			}
			if dup[id] {
				issues = append(issues, frontmatter.Issue{Line: i, Msg: fmt.Sprintf("duplicate decision id %s in marker %s", id, mk.Key)})
			}
			dup[id] = true
		}
		if len(bad) > 0 {
			issues = append(issues, frontmatter.Issue{Line: i, Msg: "invalid decision id(s) in marker: " + strings.Join(bad, ", ")})
			continue
		}
		if first, ok := seen[mk.Key]; ok {
			issues = append(issues, frontmatter.Issue{Line: i, Msg: fmt.Sprintf("duplicate marker key '%s' (first at line %d)", mk.Key, first+1)})
			continue
		}
		seen[mk.Key] = i
		mk.IDs = rest
		found = append(found, mk)
	}
	return found, issues
}
