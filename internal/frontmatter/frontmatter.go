// Package frontmatter parses the strict header subset: `key: value` lines between two delimiters.
package frontmatter

import (
	"fmt"
	"regexp"
	"strings"
)

// Issue is a problem found at a line index (0-based).
type Issue struct {
	Line int
	Msg  string
}

var lineRx = regexp.MustCompile(`^([a-z_][a-z0-9_]*):(?: (.*))?$`)

// Header is a parsed front-matter block.
type Header struct {
	Fields map[string]string // raw values, trimmed
	Lines  map[string]int    // key -> line index
	Order  []string          // keys in file order
	End    int               // line index of the closing delimiter
}

// Text returns the raw value of a field ("" when absent).
func (h *Header) Text(key string) string { return h.Fields[key] }

// Items returns a list field split on whitespace.
func (h *Header) Items(key string) []string { return strings.Fields(h.Fields[key]) }

// Has reports whether the field is present (even empty).
func (h *Header) Has(key string) bool {
	_, ok := h.Fields[key]
	return ok
}

// HasHeader reports whether lines start with the delimiter.
func HasHeader(lines []string, delimiter string) bool {
	return len(lines) > 0 && strings.TrimRight(lines[0], " \t") == delimiter
}

// Parse reads the header. It returns nil when the block is missing or not closed.
func Parse(lines []string, delimiter string) (*Header, []Issue) {
	if !HasHeader(lines, delimiter) {
		return nil, []Issue{{0, "missing front-matter"}}
	}
	h := &Header{Fields: map[string]string{}, Lines: map[string]int{}}
	var issues []Issue
	for i := 1; i < len(lines); i++ {
		line := strings.TrimRight(lines[i], " \t")
		if line == delimiter {
			h.End = i
			return h, issues
		}
		m := lineRx.FindStringSubmatch(line)
		if m == nil {
			issues = append(issues, Issue{i, fmt.Sprintf("invalid front-matter line: %q", line)})
			continue
		}
		key := m[1]
		if _, dup := h.Fields[key]; dup {
			issues = append(issues, Issue{i, "duplicate field: " + key})
			continue
		}
		h.Fields[key] = strings.TrimSpace(m[2])
		h.Lines[key] = i
		h.Order = append(h.Order, key)
	}
	return nil, append(issues, Issue{0, "front-matter is not closed"})
}

func render(key, value string) string {
	if value == "" {
		return key + ":"
	}
	return key + ": " + value
}

// Set rewrites a field in place, or inserts it before the closing delimiter when absent.
// It returns the updated lines; the header is kept in step.
func Set(lines []string, h *Header, key, value string) []string {
	value = strings.TrimSpace(value)
	if i, ok := h.Lines[key]; ok {
		lines[i] = render(key, value)
		h.Fields[key] = value
		return lines
	}
	at := h.End
	lines = append(lines[:at], append([]string{render(key, value)}, lines[at:]...)...)
	for k, i := range h.Lines {
		if i >= at {
			h.Lines[k] = i + 1
		}
	}
	h.Fields[key] = value
	h.Lines[key] = at
	h.Order = append(h.Order, key)
	h.End++
	return lines
}

// Rename changes a field name in place, keeping its value and position.
func Rename(lines []string, h *Header, from, to string) {
	i, ok := h.Lines[from]
	if !ok {
		return
	}
	v := h.Fields[from]
	lines[i] = render(to, v)
	delete(h.Fields, from)
	delete(h.Lines, from)
	h.Fields[to] = v
	h.Lines[to] = i
	for n, k := range h.Order {
		if k == from {
			h.Order[n] = to
		}
	}
}
