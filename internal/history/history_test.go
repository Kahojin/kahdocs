package history

import (
	"reflect"
	"strings"
	"testing"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/frontmatter"
	"github.com/kahojin/kahdocs/internal/markers"
)

var cfg = config.Defaults()

const (
	a1 = "D-aaaaaa"
	a2 = "D-bbbbbb"
	a3 = "D-cccccc"
	a5 = "D-eeeeee"
	a9 = "D-zzzzzz"
)

func find(t *testing.T, lines ...string) (Section, []frontmatter.Issue) {
	t.Helper()
	return Find(cfg, append([]string{"## History"}, lines...), 0)
}

func msgs(issues []frontmatter.Issue) string {
	var out []string
	for _, i := range issues {
		out = append(out, i.Msg)
	}
	return strings.Join(out, " | ")
}

func TestReplay(t *testing.T) {
	sec, issues := find(t,
		"- 2026-11-12T10:00 ; k ; + a>"+a3+" ; -- b>"+a2,
		"- 2026-11-11T09:30 ; k ; verified",
		"- 2026-11-10T08:00 ; k ; ++ b>"+a2,
		"- 2026-11-01T12:00 ; k ; ++ a>"+a1,
		"- 2026-10-30T12:00 ; k",
	)
	if len(issues) > 0 {
		t.Fatal(msgs(issues))
	}
	st, issues := Replay(sec)
	if len(issues) > 0 {
		t.Fatal(msgs(issues))
	}
	if !reflect.DeepEqual(st.Keys, map[string]map[string]bool{"a": {a1: true, a3: true}}) {
		t.Errorf("keys: %v", st.Keys)
	}
	if !reflect.DeepEqual(st.Dates, map[string]string{"a": "2026-11-12T10:00"}) {
		t.Errorf("dates: %v", st.Dates)
	}
	if !st.Retired["b"] || st.LastChange != "2026-11-12T10:00" || st.LastSync != "2026-11-12T10:00" {
		t.Errorf("state: %+v", st)
	}
}

func TestReplayOrdersByStamp(t *testing.T) {
	// entries merged from two branches, out of file order: replay follows the stamps
	sec, _ := find(t,
		"- 2026-11-10T08:00 ; k ; + a>"+a2,
		"- 2026-11-12T10:00 ; k ; - a>"+a1,
		"- 2026-11-01T12:00 ; k ; ++ a>"+a1,
	)
	st, issues := Replay(sec)
	if len(issues) > 0 {
		t.Fatal(msgs(issues))
	}
	if !reflect.DeepEqual(st.Keys["a"], map[string]bool{a2: true}) || st.LastChange != "2026-11-12T10:00" {
		t.Errorf("state: %+v", st)
	}
}

func TestReplayErrors(t *testing.T) {
	sec, _ := find(t,
		"- 2026-11-12T00:00 ; k ; ++ b>"+a2,
		"- 2026-11-11T00:00 ; k ; -- b>"+a9,
		"- 2026-11-01T00:00 ; k ; ++ b>"+a2,
	)
	_, issues := Replay(sec)
	m := msgs(issues)
	if !strings.Contains(m, "must list its current decisions") || !strings.Contains(m, "already exists or was retired") {
		t.Errorf("issues: %s", m)
	}
}

func TestParseErrors(t *testing.T) {
	_, issues := find(t, "- v3 ; 2026-11-12 ; k", "- 2026-11-12T10:00 ; k ; ?? a", "not an entry")
	if len(issues) != 3 {
		t.Errorf("issues: %s", msgs(issues))
	}
}

func TestDiffAndRenderRoundtrip(t *testing.T) {
	first := "- 2026-11-01T12:00 ; k ; ++ a>" + a1 + "," + a2 + " ; ++ gone>" + a5
	sec, _ := find(t, first)
	st, _ := Replay(sec)
	current := []markers.Marker{{Key: "a", IDs: []string{a1, a3}}, {Key: "new"}}
	ops, reused := Diff(st, current)
	if len(reused) > 0 {
		t.Fatal(reused)
	}
	line := RenderEntry(cfg, "2026-11-12T10:00", "k", ops, false)
	want := "- 2026-11-12T10:00 ; k ; ++ new ; + a>" + a3 + " ; - a>" + a2 + " ; -- gone>" + a5
	if line != want {
		t.Fatalf("render:\n%s\n%s", line, want)
	}
	sec2, issues := find(t, line, first)
	if len(issues) > 0 {
		t.Fatal(msgs(issues))
	}
	st2, issues := Replay(sec2)
	if len(issues) > 0 {
		t.Fatal(msgs(issues))
	}
	if ops, reused := Diff(st2, current); len(ops) > 0 || len(reused) > 0 {
		t.Errorf("not converged: %v %v", ops, reused)
	}
	if _, reused := Diff(st2, []markers.Marker{{Key: "gone"}, {Key: "a", IDs: []string{a1, a3}}, {Key: "new"}}); !reflect.DeepEqual(reused, []string{"gone"}) {
		t.Errorf("retired key reuse not reported: %v", reused)
	}
}
