// Package gitx is a thin git wrapper. Read helpers degrade to empty results when git cannot answer.
package gitx

import (
	"bytes"
	"fmt"
	"os/exec"
	"path/filepath"
	"strings"
)

// Run executes git in dir and returns stdout. The error carries stderr.
func Run(dir string, args ...string) (string, error) {
	return RunInput(dir, nil, args...)
}

// RunInput executes git with stdin.
func RunInput(dir string, stdin []byte, args ...string) (string, error) {
	full := append([]string{"-c", "core.quotepath=off"}, args...)
	cmd := exec.Command("git", full...)
	cmd.Dir = dir
	if stdin != nil {
		cmd.Stdin = bytes.NewReader(stdin)
	}
	var out, errb bytes.Buffer
	cmd.Stdout, cmd.Stderr = &out, &errb
	if err := cmd.Run(); err != nil {
		msg := strings.TrimSpace(errb.String())
		if msg == "" {
			msg = err.Error()
		}
		return out.String(), fmt.Errorf("git %s: %s", strings.Join(args, " "), msg)
	}
	return out.String(), nil
}

func lines(s string) []string {
	var out []string
	for _, l := range strings.Split(strings.ReplaceAll(s, "\r\n", "\n"), "\n") {
		if l != "" {
			out = append(out, l)
		}
	}
	return out
}

// Toplevel returns the repository root containing dir.
func Toplevel(dir string) (string, error) {
	out, err := Run(dir, "rev-parse", "--show-toplevel")
	if err != nil {
		return "", err
	}
	return filepath.FromSlash(strings.TrimSpace(out)), nil
}

// HasHead reports whether the repository has at least one commit.
func HasHead(root string) bool {
	_, err := Run(root, "rev-parse", "--verify", "-q", "HEAD")
	return err == nil
}

// RevParse resolves a revision to a commit hash.
func RevParse(root, rev string) (string, error) {
	out, err := Run(root, "rev-parse", "--verify", "-q", rev+"^{commit}")
	if err != nil {
		return "", fmt.Errorf("unknown revision %q", rev)
	}
	return strings.TrimSpace(out), nil
}

// MergeBase returns the merge-base of two revisions.
func MergeBase(root, a, b string) (string, error) {
	out, err := Run(root, "merge-base", a, b)
	if err != nil {
		return "", err
	}
	return strings.TrimSpace(out), nil
}

// LsFiles lists tracked files (repo-relative, slash-separated).
func LsFiles(root string) []string {
	out, err := Run(root, "ls-files", "-z")
	if err != nil {
		return nil
	}
	var files []string
	for _, p := range strings.Split(out, "\x00") {
		if p != "" {
			files = append(files, p)
		}
	}
	return files
}

// LsTree lists files under folder at rev.
func LsTree(root, rev, folder string) []string {
	out, err := Run(root, "ls-tree", "-r", "--name-only", rev, "--", folder)
	if err != nil {
		return nil
	}
	return lines(out)
}

// UserName returns git config user.name.
func UserName(root string) string {
	out, err := Run(root, "config", "user.name")
	if err != nil {
		return ""
	}
	return strings.TrimSpace(out)
}

// IsIgnored reports whether a repo-relative path is git-ignored.
func IsIgnored(root, rel string) bool {
	_, err := Run(root, "check-ignore", "-q", "--no-index", rel)
	return err == nil
}

// GitDir returns the absolute git directory (hooks, config).
func GitDir(root string) (string, error) {
	out, err := Run(root, "rev-parse", "--absolute-git-dir")
	if err != nil {
		return "", err
	}
	return filepath.FromSlash(strings.TrimSpace(out)), nil
}

// ExpandBraces turns `a/{b,c}/**` into [`a/b/**`, `a/c/**`]; nested and repeated groups supported.
func ExpandBraces(pattern string) []string {
	depth, start := 0, -1
	for i, ch := range pattern {
		switch {
		case ch == '{':
			if depth == 0 {
				start = i
			}
			depth++
		case ch == '}' && depth > 0:
			depth--
			if depth != 0 {
				continue
			}
			inner := pattern[start+1 : i]
			var parts []string
			level, last := 0, 0
			for j, c := range inner {
				switch {
				case c == '{':
					level++
				case c == '}':
					level--
				case c == ',' && level == 0:
					parts = append(parts, inner[last:j])
					last = j + 1
				}
			}
			parts = append(parts, inner[last:])
			if len(parts) == 1 {
				return []string{pattern} // "{x}" without comma: literal
			}
			head, tail := pattern[:start], pattern[i+1:]
			var out []string
			for _, p := range parts {
				out = append(out, ExpandBraces(head+p+tail)...)
			}
			return out
		}
	}
	return []string{pattern}
}

// ExpandAll expands every pattern, keeping first-seen order without duplicates.
func ExpandAll(patterns []string) []string {
	seen := map[string]bool{}
	var out []string
	for _, p := range patterns {
		for _, e := range ExpandBraces(p) {
			if !seen[e] {
				seen[e] = true
				out = append(out, e)
			}
		}
	}
	return out
}

// Pathspecs builds git glob pathspecs from include and exclude globs.
func Pathspecs(includes, excludes []string) []string {
	var specs []string
	for _, g := range ExpandAll(includes) {
		specs = append(specs, ":(glob)"+g)
	}
	for _, g := range ExpandAll(excludes) {
		specs = append(specs, ":(glob,exclude)"+g)
	}
	return specs
}
