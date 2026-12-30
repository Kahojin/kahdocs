package config

import (
	"strings"
	"testing"
)

func TestDefaults(t *testing.T) {
	c := Defaults()
	if c.MustDecisionType() != "decision" {
		t.Fatal("decision type")
	}
	if !c.Rx.DecisionID.MatchString("D-k3f7qa") || c.Rx.DecisionID.MatchString("D-k3f7q1") || c.Rx.DecisionID.MatchString("D0042") {
		t.Error("decision id regex")
	}
	m := c.Rx.SpecRef.FindStringSubmatch("see spec:billing/payouts#payment-account.")
	if m == nil || m[1] != "billing/payouts" || m[2] != "payment-account" {
		t.Errorf("spec ref: %v", m)
	}
	if m := c.Rx.Todo.FindStringSubmatch("// TODO(D-abcdef) later"); m == nil || m[1] != "D-abcdef" {
		t.Errorf("todo: %v", m)
	}
	if Has(c.Decision.InitialStatuses, "accepted") {
		t.Error("accepted must not be an initial status")
	}
}

func TestOverridesMerge(t *testing.T) {
	c, err := Build([]byte("kahdocs = \">=0.4\"\n[project]\ndocs_root = \"documentation\"\ntimezone = \"Europe/Paris\"\n[types.note]\nfolder = \"notes\"\nrequired = [\"purpose\"]\n"))
	if err != nil {
		t.Fatal(err)
	}
	if c.Project.DocsRoot != "documentation" || c.Project.Language != "en" {
		t.Errorf("project merge: %+v", c.Project)
	}
	if _, ok := c.Types["spec"]; !ok {
		t.Error("default types lost")
	}
	if c.Types["note"].Folder != "notes" {
		t.Error("project type missing")
	}
	if c.Loc.String() != "Europe/Paris" {
		t.Error("timezone")
	}
}

func TestUnknownKeyRejected(t *testing.T) {
	_, err := Build([]byte("[project]\ndocs_rot = \"x\"\n"))
	if err == nil || !strings.Contains(err.Error(), "docs_rot") {
		t.Fatalf("expected unknown key error, got %v", err)
	}
}

func TestTimestamps(t *testing.T) {
	c, err := Build([]byte("[project]\ntimezone = \"Europe/Paris\"\n"))
	if err != nil {
		t.Fatal(err)
	}
	ts, err := c.ParseStamp("2026-12-19T14:02")
	if err != nil {
		t.Fatal(err)
	}
	if got := c.FormatInstant(ts); got != "2026-12-19T14:02+01:00" {
		t.Errorf("instant: %s", got)
	}
	back, err := c.ParseInstant("2026-12-19T13:02Z")
	if err != nil || !back.Equal(ts) {
		t.Errorf("instant parse: %v %v", back, err)
	}
	if _, err := c.ParseStamp("2026-12-19"); err == nil {
		t.Error("day-only stamp accepted")
	}
}
