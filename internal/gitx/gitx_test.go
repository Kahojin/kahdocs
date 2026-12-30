package gitx

import (
	"reflect"
	"testing"
)

func TestExpandBraces(t *testing.T) {
	cases := map[string][]string{
		"a/{b,c}/**":      {"a/b/**", "a/c/**"},
		"x/{a,b{1,2}}.py": {"x/a.py", "x/b1.py", "x/b2.py"},
		"{a,b}/{c,d}":     {"a/c", "a/d", "b/c", "b/d"},
		"plain/**":        {"plain/**"},
		"lit/{x}/y":       {"lit/{x}/y"},
	}
	for in, want := range cases {
		if got := ExpandBraces(in); !reflect.DeepEqual(got, want) {
			t.Errorf("ExpandBraces(%q) = %v, want %v", in, got, want)
		}
	}
	if got := ExpandAll([]string{"a/{b,c}", "a/b"}); !reflect.DeepEqual(got, []string{"a/b", "a/c"}) {
		t.Errorf("ExpandAll = %v", got)
	}
	if got := Pathspecs([]string{"src/**"}, []string{"**/*.svg"}); !reflect.DeepEqual(got, []string{":(glob)src/**", ":(glob,exclude)**/*.svg"}) {
		t.Errorf("Pathspecs = %v", got)
	}
}
