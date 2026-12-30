package frontmatter

import (
	"reflect"
	"testing"
)

func TestFieldsAndLists(t *testing.T) {
	lines := []string{"---", "id: billing/payouts", "code: a/** b/*.py", "targets:", "---", "body"}
	h, issues := Parse(lines, "---")
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	if h.Text("id") != "billing/payouts" || !reflect.DeepEqual(h.Items("code"), []string{"a/**", "b/*.py"}) ||
		len(h.Items("targets")) != 0 || !h.Has("targets") || h.End != 4 {
		t.Errorf("%+v", h)
	}
}

func TestErrors(t *testing.T) {
	_, issues := Parse([]string{"---", "id: a", "id: b", "not a field", "---"}, "---")
	if len(issues) != 2 || issues[0].Line != 2 || issues[1].Line != 3 {
		t.Errorf("%v", issues)
	}
	h, issues := Parse([]string{"---", "id: a"}, "---")
	if h != nil || len(issues) != 1 || issues[0].Msg != "front-matter is not closed" {
		t.Errorf("%v %v", h, issues)
	}
}

func TestSetAndRename(t *testing.T) {
	lines := []string{"---", "id: a", "status: open", "---", "body"}
	h, _ := Parse(lines, "---")
	lines = Set(lines, h, "status", "accepted")
	lines = Set(lines, h, "approved_by", "kahojin")
	lines = Set(lines, h, "id", "a")
	Rename(lines, h, "status", "state")
	want := []string{"---", "id: a", "state: accepted", "approved_by: kahojin", "---", "body"}
	if !reflect.DeepEqual(lines, want) {
		t.Fatalf("%q", lines)
	}
	if h.End != 4 || h.Lines["approved_by"] != 3 || h.Text("state") != "accepted" {
		t.Errorf("%+v", h)
	}
	re, _ := Parse(lines, "---")
	if !reflect.DeepEqual(re.Fields, h.Fields) || !reflect.DeepEqual(re.Lines, h.Lines) {
		t.Errorf("header out of step: %+v vs %+v", re, h)
	}
}
