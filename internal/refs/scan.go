// Package refs finds references: spec:<id>#<key>, decision ids and TODO(<id>), in docs and tracked code.
package refs

import (
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/markers"
)

// Kinds of reference.
const (
	KindSpec     = "spec"
	KindDecision = "decision"
	KindTodo     = "todo"
)

// Ref is one reference found in a file.
type Ref struct {
	Kind   string `json:"kind"`
	Target string `json:"target"` // doc id or decision id
	Key    string `json:"key,omitempty"`
	Rel    string `json:"file"`
	Line   int    `json:"line"`
	InDoc  bool   `json:"in_doc"`
}

func isWordByte(b byte) bool {
	return b == '_' || b == '-' || (b >= '0' && b <= '9') || (b >= 'a' && b <= 'z') || (b >= 'A' && b <= 'Z')
}

// DecisionIDs returns the decision ids in text with their byte spans, standalone tokens only.
func DecisionIDs(cfg *config.Config, text string) [][2]int {
	var out [][2]int
	for _, loc := range cfg.Rx.DecisionIn.FindAllStringIndex(text, -1) {
		if loc[0] > 0 && isWordByte(text[loc[0]-1]) {
			continue
		}
		if loc[1] < len(text) && isWordByte(text[loc[1]]) {
			continue
		}
		out = append(out, [2]int{loc[0], loc[1]})
	}
	return out
}

// ScanLine appends the references of one line.
func ScanLine(cfg *config.Config, text, rel string, line int, inDoc bool, out *[]Ref) {
	for _, m := range cfg.Rx.SpecRef.FindAllStringSubmatch(text, -1) {
		*out = append(*out, Ref{Kind: KindSpec, Target: m[1], Key: m[2], Rel: rel, Line: line, InDoc: inDoc})
	}
	var todoSpans [][]int
	for _, m := range cfg.Rx.Todo.FindAllStringSubmatchIndex(text, -1) {
		*out = append(*out, Ref{Kind: KindTodo, Target: text[m[2]:m[3]], Rel: rel, Line: line, InDoc: inDoc})
		todoSpans = append(todoSpans, []int{m[2], m[3]})
	}
	for _, span := range DecisionIDs(cfg, text) {
		inTodo := false
		for _, s := range todoSpans {
			if span[0] >= s[0] && span[0] < s[1] {
				inTodo = true
			}
		}
		if !inTodo {
			*out = append(*out, Ref{Kind: KindDecision, Target: text[span[0]:span[1]], Rel: rel, Line: line, InDoc: inDoc})
		}
	}
}

// StripCodeSpans removes inline code spans (any backtick run length, CommonMark-style matching).
func StripCodeSpans(s string) string {
	if !strings.Contains(s, "`") {
		return s
	}
	var b strings.Builder
	i := 0
	for i < len(s) {
		if s[i] != '`' {
			b.WriteByte(s[i])
			i++
			continue
		}
		n := 0
		for i+n < len(s) && s[i+n] == '`' {
			n++
		}
		closeAt := -1
		for j := i + n; j < len(s); {
			if s[j] != '`' {
				j++
				continue
			}
			m := 0
			for j+m < len(s) && s[j+m] == '`' {
				m++
			}
			if m == n {
				closeAt = j
				break
			}
			j += m
		}
		if closeAt < 0 {
			b.WriteString(s[i : i+n]) // unmatched run: literal backticks
			i += n
			continue
		}
		i = closeAt + n
	}
	return b.String()
}

// Line is a body line of a document prepared for scanning.
type Line struct {
	Index int
	Text  string
}

// DocLines returns body lines without fenced blocks and inline code spans (examples, not refs).
func DocLines(lines []string, bodyStart int) []Line {
	skip := markers.FencedLines(lines)
	var out []Line
	for i := bodyStart; i < len(lines); i++ {
		if !skip[i] {
			out = append(out, Line{i, StripCodeSpans(lines[i])})
		}
	}
	return out
}
