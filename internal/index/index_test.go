package index_test

import (
	"strings"
	"testing"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/index"
	"github.com/kahojin/kahdocs/internal/refs"
	"github.com/kahojin/kahdocs/internal/testrepo"
)

func TestBuildAndRefs(t *testing.T) {
	r := testrepo.New(t)
	r.Write(".kahdocs/config.toml", "")
	r.Write("docs/specs/billing.md", "---\nid: billing\ntype: spec\ntitle: Billing\ncode: src/**\n---\n\n## Gate\nKHD:Decisions:gate D-aaaaaa @2026-11-12T10:00\nSee spec:users#roles.\n\n## History\n- 2026-11-12T10:00 ; k ; ++ gate>D-aaaaaa\n")
	r.Write("docs/notes/readme.md", "no header\n")
	r.Write("docs/specs/bom.md", "\ufeff---\r\nid: bom\r\ntype: other\r\ntitle: B\r\npurpose: p\r\n---\r\nbody\r\n")
	r.Write("src/a.go", "// TODO(D-bbbbbb) later\n")
	r.Write(".claude/rules/khd-x.md", "D-cccccc\n")
	r.Commit("init")

	cfg, err := config.Load(r.Root)
	if err != nil {
		t.Fatal(err)
	}
	x, err := index.Build(cfg)
	if err != nil {
		t.Fatal(err)
	}
	if len(x.Docs) != 2 || strings.Join(x.Unheaded, ",") != "docs/notes/readme.md" {
		t.Fatalf("docs=%d unheaded=%v", len(x.Docs), x.Unheaded)
	}
	spec := x.Get("billing")
	if spec == nil || len(spec.Markers) != 1 || len(spec.History.Entries) != 1 || len(spec.Issues) > 0 {
		t.Fatalf("spec: %+v", spec)
	}
	b := x.Get("bom")
	if b == nil || !b.BOM || b.Newline != "\r\n" || len(b.Issues) != 1 {
		t.Fatalf("bom doc: %+v", b)
	}
	if err := b.Write(); err != nil {
		t.Fatal(err)
	}
	if got := r.Read("docs/specs/bom.md"); strings.HasPrefix(got, "\ufeff") || !strings.HasSuffix(got, "body\r\n") {
		t.Errorf("rewrite: %q", got)
	}

	all := refs.Scan(cfg, x, true)
	var kinds []string
	for _, ref := range all {
		kinds = append(kinds, ref.Kind+":"+ref.Target+":"+ref.Rel)
	}
	got := strings.Join(kinds, " ")
	if got != "spec:users:docs/specs/billing.md todo:D-bbbbbb:src/a.go" {
		t.Errorf("refs: %s", got)
	}
	if rel := refs.Related(cfg, spec); strings.Join(rel, ",") != "users" {
		t.Errorf("related: %v", rel)
	}
}
