package integrate

import (
	"errors"
	"os"
	"os/exec"
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/history"
	"github.com/kahojin/kahdocs/internal/index"
)

// split separates a document into its lines without history entries and the entries.
func split(cfg *config.Config, text string) (lines []string, entries []string, ok bool) {
	d := index.Parse(cfg, "", "", text)
	if d == nil || !d.HasHistory() {
		return nil, nil, false
	}
	skip := map[int]bool{}
	for _, l := range d.History.Lines {
		skip[l] = true
		entries = append(entries, d.Lines[l])
	}
	for i, l := range d.Lines {
		if !skip[i] {
			lines = append(lines, l)
		}
	}
	return lines, entries, true
}

// mergeFile runs git merge-file and returns the merged text and the conflict count.
func mergeFile(dir, ours, base, theirs string) (string, int, error) {
	files := make([]string, 3)
	for i, content := range []string{ours, base, theirs} {
		f, err := os.CreateTemp("", "kd-merge-*")
		if err != nil {
			return "", 0, err
		}
		files[i] = f.Name()
		defer os.Remove(f.Name())
		if _, err := f.WriteString(content); err != nil {
			f.Close()
			return "", 0, err
		}
		f.Close()
	}
	cmd := exec.Command("git", "merge-file", "-p", "-L", "ours", "-L", "base", "-L", "theirs", files[0], files[1], files[2])
	cmd.Dir = dir
	out, err := cmd.Output()
	var exit *exec.ExitError
	if errors.As(err, &exit) && exit.ExitCode() > 0 && exit.ExitCode() < 128 {
		return string(out), exit.ExitCode(), nil
	}
	if err != nil {
		return "", 0, err
	}
	return string(out), 0, nil
}

func normalize(s string) string { return strings.ReplaceAll(s, "\r\n", "\n") }

func joinLines(lines []string) string {
	if len(lines) == 0 {
		return ""
	}
	return strings.Join(lines, "\n") + "\n"
}

// Merge is the kahdocs merge driver: three-way merge of the document without its history
// entries, then the union of the entries of both sides, newest first. It writes the result
// to oursPath and returns the number of conflicts left in it.
func Merge(cfg *config.Config, basePath, oursPath, theirsPath string) (int, error) {
	read := func(p string) (string, error) {
		b, err := os.ReadFile(p)
		return normalize(string(b)), err
	}
	base, err := read(basePath)
	if err != nil {
		return 0, err
	}
	ours, err := read(oursPath)
	if err != nil {
		return 0, err
	}
	theirs, err := read(theirsPath)
	if err != nil {
		return 0, err
	}
	dir := "."
	if cfg != nil {
		dir = cfg.Root
	}
	oL, oE, okO := split(cfg, ours)
	tL, tE, okT := split(cfg, theirs)
	bL, _, okB := split(cfg, base)
	if cfg == nil || !okO || !okT {
		merged, conflicts, err := mergeFile(dir, ours, base, theirs)
		if err != nil {
			return 0, err
		}
		return conflicts, os.WriteFile(oursPath, []byte(merged), 0o644)
	}
	baseBody := base
	if okB {
		baseBody = joinLines(bL)
	}
	merged, conflicts, err := mergeFile(dir, joinLines(oL), baseBody, joinLines(tL))
	if err != nil {
		return 0, err
	}
	// union of entries, newest first; ties keep our order first
	seen := map[string]bool{}
	type entry struct {
		line string
		key  string
		pos  int
	}
	var all []entry
	for _, l := range append(append([]string{}, oE...), tE...) {
		if seen[l] {
			continue
		}
		seen[l] = true
		key := ""
		if e, msg := history.ParseEntry(cfg, strings.TrimPrefix(l, cfg.History.EntryPrefix), 0); msg == "" {
			key = e.Stamp
		}
		all = append(all, entry{l, key, len(all)})
	}
	sort.SliceStable(all, func(i, j int) bool { return all[i].key > all[j].key })
	lines := strings.Split(strings.TrimSuffix(merged, "\n"), "\n")
	d := index.Parse(cfg, "", "", merged)
	at := -1
	if d != nil && d.HasHistory() {
		at = d.History.Heading + 1
	}
	var ins []string
	for _, e := range all {
		ins = append(ins, e.line)
	}
	var out []string
	if at < 0 {
		// heading lost in a conflict: keep every entry visible, as a conflict
		out = append(append(append(lines, "<<<<<<< kahdocs: history entries (heading not found)"), ins...), ">>>>>>> kahdocs")
		conflicts++
	} else {
		out = append(append(append([]string{}, lines[:at]...), ins...), lines[at:]...)
	}
	return conflicts, os.WriteFile(oursPath, []byte(strings.Join(out, "\n")+"\n"), 0o644)
}
