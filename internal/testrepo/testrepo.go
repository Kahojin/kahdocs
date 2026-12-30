// Package testrepo provides throw-away git repositories for tests.
package testrepo

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// Repo is a temporary git repository.
type Repo struct {
	T    *testing.T
	Root string
}

// New creates an empty repository with a fixed identity.
func New(t *testing.T) *Repo {
	t.Helper()
	r := &Repo{T: t, Root: t.TempDir()}
	r.Git("init", "-q", "-b", "main")
	r.Git("config", "user.name", "tester")
	r.Git("config", "user.email", "tester@example.invalid")
	r.Git("config", "core.autocrlf", "false")
	r.Git("config", "commit.gpgsign", "false")
	return r
}

// Git runs git and fails the test on error.
func (r *Repo) Git(args ...string) string {
	r.T.Helper()
	cmd := exec.Command("git", args...)
	cmd.Dir = r.Root
	out, err := cmd.CombinedOutput()
	if err != nil {
		r.T.Fatalf("git %s: %v\n%s", strings.Join(args, " "), err, out)
	}
	return string(out)
}

// GitErr runs git and returns its error instead of failing.
func (r *Repo) GitErr(args ...string) (string, error) {
	cmd := exec.Command("git", args...)
	cmd.Dir = r.Root
	out, err := cmd.CombinedOutput()
	return string(out), err
}

// Path returns the absolute path of a repo-relative path.
func (r *Repo) Path(rel string) string { return filepath.Join(r.Root, filepath.FromSlash(rel)) }

// Write creates a file with its parent folders.
func (r *Repo) Write(rel, text string) {
	r.T.Helper()
	p := r.Path(rel)
	if err := os.MkdirAll(filepath.Dir(p), 0o755); err != nil {
		r.T.Fatal(err)
	}
	if err := os.WriteFile(p, []byte(text), 0o644); err != nil {
		r.T.Fatal(err)
	}
}

// Read returns a file's content.
func (r *Repo) Read(rel string) string {
	r.T.Helper()
	b, err := os.ReadFile(r.Path(rel))
	if err != nil {
		r.T.Fatal(err)
	}
	return string(b)
}

// Exists reports whether a repo-relative path exists.
func (r *Repo) Exists(rel string) bool {
	_, err := os.Stat(r.Path(rel))
	return err == nil
}

// Replace substitutes the first occurrence of old in a file.
func (r *Repo) Replace(rel, old, new string) {
	r.T.Helper()
	text := r.Read(rel)
	if !strings.Contains(text, old) {
		r.T.Fatalf("%q not in %s", old, rel)
	}
	r.Write(rel, strings.Replace(text, old, new, 1))
}

// Commit stages everything and commits.
func (r *Repo) Commit(message string) {
	r.T.Helper()
	r.Git("add", "-A")
	r.Git("commit", "-q", "--no-verify", "-m", message)
}
