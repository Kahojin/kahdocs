package refs

import (
	"testing"

	"github.com/kahojin/kahdocs/internal/config"
)

var cfg = config.Defaults()

func TestScanLine(t *testing.T) {
	var out []Ref
	ScanLine(cfg, "see spec:billing/payouts#gate and D-aaaaaa, TODO(D-bbbbbb) XD-cccccc D-ddddddd", "f.go", 3, false, &out)
	want := []Ref{
		{Kind: KindSpec, Target: "billing/payouts", Key: "gate", Rel: "f.go", Line: 3},
		{Kind: KindTodo, Target: "D-bbbbbb", Rel: "f.go", Line: 3},
		{Kind: KindDecision, Target: "D-aaaaaa", Rel: "f.go", Line: 3},
	}
	if len(out) != len(want) {
		t.Fatalf("%+v", out)
	}
	for i := range want {
		if out[i] != want[i] {
			t.Errorf("%d: %+v", i, out[i])
		}
	}
}

func TestStripCodeSpans(t *testing.T) {
	cases := map[string]string{
		"a `D-aaaaaa` b":       "a  b",
		"a ``x ` D-aaaaaa`` b": "a  b",
		"lone ` tick D-aaaaaa": "lone ` tick D-aaaaaa",
		"no ticks":             "no ticks",
	}
	for in, want := range cases {
		if got := StripCodeSpans(in); got != want {
			t.Errorf("%q -> %q, want %q", in, got, want)
		}
	}
}

func TestDocLines(t *testing.T) {
	got := DocLines([]string{"---", "id: x", "---", "real D-aaaaaa", "```", "D-bbbbbb", "```", "`D-cccccc`"}, 3)
	if len(got) != 2 || got[0].Index != 3 || got[1].Text != "" {
		t.Errorf("%+v", got)
	}
}
