package gitx

import (
	"bytes"
	"fmt"
	"sort"
	"strconv"
	"strings"
	"time"
)

// ZeroCommit is what blame reports for lines not committed yet.
const ZeroCommit = "0000000000000000000000000000000000000000"

// CatFiles reads many blobs in one process. Specs are "<rev>:<path>"; missing ones are absent
// from the result.
func CatFiles(root string, specs []string) (map[string][]byte, error) {
	out := map[string][]byte{}
	if len(specs) == 0 {
		return out, nil
	}
	var in bytes.Buffer
	for _, s := range specs {
		in.WriteString(s)
		in.WriteByte('\n')
	}
	raw, err := RunInput(root, in.Bytes(), "cat-file", "--batch")
	if err != nil {
		return nil, err
	}
	data := []byte(raw)
	for _, spec := range specs {
		nl := bytes.IndexByte(data, '\n')
		if nl < 0 {
			return nil, fmt.Errorf("cat-file: truncated output at %s", spec)
		}
		head := string(data[:nl])
		data = data[nl+1:]
		if strings.HasSuffix(head, " missing") || strings.HasSuffix(head, " ambiguous") {
			continue
		}
		fields := strings.Fields(head)
		if len(fields) != 3 {
			return nil, fmt.Errorf("cat-file: unexpected header %q", head)
		}
		size, err := strconv.Atoi(fields[2])
		if err != nil || size+1 > len(data) {
			return nil, fmt.Errorf("cat-file: bad size in %q", head)
		}
		if fields[1] == "blob" {
			out[spec] = data[:size]
		}
		data = data[size+1:]
	}
	return out, nil
}

// BlameLine returns the commit that last changed a line (1-based) of a file at HEAD and in the
// working tree; ZeroCommit when the line is not committed. Ignored revisions are skipped the way
// `git blame --ignore-rev` does (mass rewrites such as a migration).
func BlameLine(root, rel string, line int, ignore ...string) (string, error) {
	args := []string{"blame", "--porcelain", "-L", fmt.Sprintf("%d,%d", line, line)}
	for _, rev := range ignore {
		args = append(args, "--ignore-rev", rev)
	}
	out, err := Run(root, append(args, "--", rel)...)
	if err != nil {
		return "", err
	}
	f := strings.Fields(out)
	if len(f) == 0 {
		return "", fmt.Errorf("blame %s:%d: empty output", rel, line)
	}
	return f[0], nil
}

// BlameTimes returns, for each line (1-based) of a file at rev, the committer time of the commit
// that last changed it, in one blame.
func BlameTimes(root, rev, rel string) (map[int]time.Time, error) {
	out, err := Run(root, "blame", "--porcelain", rev, "--", rel)
	if err != nil {
		return nil, err
	}
	times := map[string]time.Time{}
	lines := map[int]string{}
	sha := ""
	for _, l := range strings.Split(strings.ReplaceAll(out, "\r\n", "\n"), "\n") {
		f := strings.Fields(l)
		switch {
		case len(f) >= 3 && len(f[0]) == 40 && !strings.HasPrefix(l, "\t"):
			sha = f[0]
			if n, err := strconv.Atoi(f[2]); err == nil {
				lines[n] = sha
			}
		case len(f) == 2 && f[0] == "committer-time":
			if sec, err := strconv.ParseInt(f[1], 10, 64); err == nil {
				times[sha] = time.Unix(sec, 0)
			}
		}
	}
	res := map[int]time.Time{}
	for n, s := range lines {
		res[n] = times[s]
	}
	return res, nil
}

// AddedBy returns the commits that added a path, newest first.
func AddedBy(root, rel string) []string {
	out, err := Run(root, "log", "--diff-filter=A", "--format=%H", "--", rel)
	if err != nil {
		return nil
	}
	return lines(out)
}

// ChangedSince lists files matching pathspecs changed by the commits after commit up to HEAD,
// ignoring the changes of the given commits (mass rewrites such as a migration).
func ChangedSince(root, commit string, pathspecs []string, ignore ...string) []string {
	if len(ignore) == 0 {
		args := append([]string{"diff", "--name-only", commit, "HEAD", "--"}, pathspecs...)
		out, err := Run(root, args...)
		if err != nil {
			return nil
		}
		return lines(out)
	}
	skip := map[string]bool{}
	for _, rev := range ignore {
		skip[rev] = true
	}
	args := append([]string{"log", "--no-renames", "--format=%x00%H", "--name-only", commit + "..HEAD", "--"}, pathspecs...)
	out, err := Run(root, args...)
	if err != nil {
		return nil
	}
	seen := map[string]bool{}
	var files []string
	current := ""
	for _, l := range lines(out) {
		if strings.HasPrefix(l, "\x00") {
			current = strings.TrimSpace(l[1:])
			continue
		}
		if !skip[current] && !seen[l] {
			seen[l] = true
			files = append(files, l)
		}
	}
	sort.Strings(files)
	return files
}

// Commit is one commit of a range.
type Commit struct {
	Hash    string
	Message string
	Files   []string // files changed by the commit (first parent)
}

// Log lists the commits of base..head, oldest first, with their messages and changed files
// (renames listed as their old and new paths).
func Log(root, base, head string, pathspecs []string) ([]Commit, error) {
	args := []string{"log", "--reverse", "--first-parent", "--no-renames", "-z", "--format=%x1e%H%x1f%B%x1f", "--name-only", base + ".." + head}
	if len(pathspecs) > 0 {
		args = append(append(args, "--"), pathspecs...)
	}
	out, err := Run(root, args...)
	if err != nil {
		return nil, err
	}
	var commits []Commit
	for _, rec := range strings.Split(out, "\x1e") {
		if strings.TrimSpace(strings.Trim(rec, "\x00")) == "" {
			continue
		}
		parts := strings.SplitN(rec, "\x1f", 3)
		if len(parts) < 3 {
			continue
		}
		c := Commit{Hash: strings.TrimSpace(parts[0]), Message: parts[1]}
		for _, f := range strings.Split(parts[2], "\x00") {
			if f = strings.TrimSpace(f); f != "" {
				c.Files = append(c.Files, f)
			}
		}
		commits = append(commits, c)
	}
	return commits, nil
}

// Trailers returns the values of a trailer key in a commit message.
func Trailers(message, key string) []string {
	var out []string
	prefix := strings.ToLower(key) + ":"
	for _, l := range strings.Split(message, "\n") {
		if strings.HasPrefix(strings.ToLower(l), prefix) {
			out = append(out, strings.TrimSpace(l[len(prefix):]))
		}
	}
	return out
}
