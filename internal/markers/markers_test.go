package markers

import (
	"reflect"
	"testing"

	"github.com/kahojin/kahdocs/internal/config"
)

var cfg = config.Defaults()

func TestParse(t *testing.T) {
	src := []string{
		"## A", "KHD:Decisions:payment-account D-aaaaaa D-bbbbbb @2026-11-12T10:00",
		"```", "KHD:Decisions:example D-cccccc @2026-11-12T10:00", "```",
		"## B", "KHD:Decisions:tax-profile @2026-11-01T09:00",
		"## C", "KHD:Decisions:new-one D-dddddd",
		"Prose mentioning KHD:Decisions: is ignored",
	}
	found, issues := Parse(cfg, src, 0)
	if len(issues) > 0 {
		t.Fatal(issues)
	}
	want := []Marker{
		{"payment-account", []string{"D-aaaaaa", "D-bbbbbb"}, "2026-11-12T10:00", 1},
		{"tax-profile", nil, "2026-11-01T09:00", 6},
		{"new-one", []string{"D-dddddd"}, "", 8},
	}
	for i := range want {
		if want[i].IDs == nil {
			want[i].IDs = []string{}
		}
		if found[i].IDs == nil {
			found[i].IDs = []string{}
		}
	}
	if !reflect.DeepEqual(found, want) {
		t.Errorf("got %+v", found)
	}
}

func TestInvalid(t *testing.T) {
	src := []string{
		"KHD:Decisions:Bad_Key D-aaaaaa", "KHD:Decisions:ok D1",
		"KHD:Decisions:x D-aaaaaa @2026-11-12", "KHD:Decisions:dup", "KHD:Decisions:dup",
		"<!-- KHD:Decisions:k D-aaaaaa -->",
	}
	_, issues := Parse(cfg, src, 0)
	var at []int
	for _, i := range issues {
		at = append(at, i.Line)
	}
	if !reflect.DeepEqual(at, []int{0, 1, 2, 4, 5}) {
		t.Errorf("issues at %v: %v", at, issues)
	}
}

func TestFences(t *testing.T) {
	src := []string{"````md", "```", "inside", "```", "````", "out", "~~~", "x", "~~~"}
	got := FencedLines(src)
	for i, want := range []bool{true, true, true, true, true, false, true, true, true} {
		if got[i] != want {
			t.Errorf("line %d fenced=%v", i, got[i])
		}
	}
}

func TestRender(t *testing.T) {
	if got := Render(cfg, "k", []string{"D-aaaaaa"}, "2026-11-12T10:00"); got != "KHD:Decisions:k D-aaaaaa @2026-11-12T10:00" {
		t.Error(got)
	}
	if got := Render(cfg, "k", nil, ""); got != "KHD:Decisions:k" {
		t.Error(got)
	}
}
