package gitx_test

import (
	"strings"
	"testing"

	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/testrepo"
)

func TestBatchHelpers(t *testing.T) {
	r := testrepo.New(t)
	r.Write("a.txt", "one\n")
	r.Write("dir/b.txt", "two\nlines\n")
	r.Commit("first")
	base := strings.TrimSpace(r.Git("rev-parse", "HEAD"))
	r.Write("dir/b.txt", "two\nchanged\n")
	r.Write("c.txt", "three\n")
	r.Commit("second\n\nDecisions: D-aaaaaa\nApproved-by: tester (D-aaaaaa)")

	blobs, err := gitx.CatFiles(r.Root, []string{base + ":a.txt", base + ":dir/b.txt", base + ":c.txt"})
	if err != nil {
		t.Fatal(err)
	}
	if string(blobs[base+":dir/b.txt"]) != "two\nlines\n" || string(blobs[base+":a.txt"]) != "one\n" {
		t.Errorf("blobs: %q", blobs)
	}
	if _, ok := blobs[base+":c.txt"]; ok {
		t.Error("missing blob returned")
	}

	commits, err := gitx.Log(r.Root, base, "HEAD", nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(commits) != 1 || strings.Join(commits[0].Files, ",") != "c.txt,dir/b.txt" {
		t.Fatalf("log: %+v", commits)
	}
	if got := gitx.Trailers(commits[0].Message, "approved-by"); len(got) != 1 || got[0] != "tester (D-aaaaaa)" {
		t.Errorf("trailers: %v", got)
	}

	if got := gitx.ChangedSince(r.Root, base, gitx.Pathspecs([]string{"dir/**"}, nil)); strings.Join(got, ",") != "dir/b.txt" {
		t.Errorf("changed: %v", got)
	}
	c, err := gitx.BlameLine(r.Root, "dir/b.txt", 2)
	if err != nil || c == base || c == gitx.ZeroCommit {
		t.Errorf("blame committed: %s %v", c, err)
	}
	r.Write("dir/b.txt", "two\nchanged\nnew\n")
	if c, _ := gitx.BlameLine(r.Root, "dir/b.txt", 3); c != gitx.ZeroCommit {
		t.Errorf("blame uncommitted: %s", c)
	}
}
