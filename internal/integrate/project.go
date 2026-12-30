package integrate

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path"
	"path/filepath"
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/assets"
	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/engine"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/index"
)

// MergeDriver is the name of the git merge driver.
const MergeDriver = "kahdocs"

// hookMarker identifies hooks written by kd.
const hookMarker = "# kahdocs-managed"

// SkillPrefix names the skills kd owns.
const SkillPrefix = "kahdocs-"

// Launcher is the project launcher, relative to the repository root: it runs the pinned kd.
const Launcher = ".kahdocs/kd"

// ConsentCommands are the kd commands gated by an `ask` permission rule, called through the
// launcher or a kd on PATH.
var ConsentCommands = []string{
	"kd decision accept", "kd decision supersede", "kd decision revoke",
	Launcher + " decision accept", Launcher + " decision supersede", Launcher + " decision revoke",
}

// sessionCommand refreshes the rules at session start; it never fails the session.
const sessionCommand = `sh "${CLAUDE_PROJECT_DIR:-.}/` + Launcher + `" sync --quiet || echo "kd unavailable: Kahdocs rules not refreshed (see .kahdocs/system.md)"`

// Report collects the changes of a sync and notices for the user.
type Report struct {
	Changes []engine.Change `json:"changes"`
	Notices []string        `json:"notices,omitempty"`
}

func (r *Report) changed(action, rel string) {
	r.Changes = append(r.Changes, engine.Change{Action: action, Path: rel})
}

// writeIfDifferent writes a file when its content differs; reports created/written.
func writeIfDifferent(r *Report, cfg *config.Config, abs string, content []byte) error {
	old, err := os.ReadFile(abs)
	if err == nil && bytes.Equal(bytes.ReplaceAll(old, []byte("\r\n"), []byte("\n")), content) {
		return nil
	}
	action := "written"
	if err != nil {
		action = "created"
	}
	if err := os.MkdirAll(filepath.Dir(abs), 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(abs, content, 0o644); err != nil {
		return err
	}
	r.changed(action, cfg.Rel(abs))
	return nil
}

func placeholders(cfg *config.Config) *strings.Replacer {
	return strings.NewReplacer(
		"{{docs_root}}", cfg.DocsRootRel(),
		"{{decisions_dir}}", cfg.Rel(cfg.DecisionDir()),
		"{{system_doc}}", config.Dir+"/system.md",
		"{{rules_dir}}", strings.Trim(cfg.Rules.OutputDir, "/"),
		"{{marker_prefix}}", cfg.Marker.Prefix,
		"{{history_heading}}", cfg.History.Heading,
		"{{kd}}", Launcher,
		"{{kd_version}}", cfg.KdVersion,
	)
}

// Sync brings every integration file up to date. full=false only regenerates rules.
func Sync(cfg *config.Config, full bool) (Report, error) {
	var r Report
	x, err := index.Build(cfg)
	if err != nil {
		return r, err
	}
	rules, err := SyncRules(cfg, x)
	r.Changes = append(r.Changes, rules...)
	if err != nil || !full {
		return r, err
	}
	steps := []func(*config.Config, *Report) error{systemDoc, launchers, gitignore}
	if cfg.Integration.Claude {
		steps = append(steps, skills, settings)
	}
	if cfg.Integration.MergeDriver {
		steps = append(steps, gitattributes, mergeDriverConfig)
	}
	if cfg.Integration.GitHooks {
		steps = append(steps, commitHook)
	}
	if cfg.Integration.GitHubActions {
		steps = append(steps, githubActions)
	}
	for _, step := range steps {
		if err := step(cfg, &r); err != nil {
			return r, err
		}
	}
	return r, nil
}

func systemDoc(cfg *config.Config, r *Report) error {
	return writeIfDifferent(r, cfg, filepath.Join(cfg.Root, config.Dir, "system.md"), []byte(placeholders(cfg).Replace(assets.SystemDoc())))
}

// launchers writes .kahdocs/kd (sh), kd.cmd and kd-resolve.ps1, keeps their line endings fixed
// and records the executable bit in git, even from Windows.
func launchers(cfg *config.Config, r *Report) error {
	dir := filepath.Join(cfg.Root, config.Dir)
	files := map[string][]byte{
		"kd":             assets.Launcher("kd"),
		"kd.cmd":         bytes.ReplaceAll(assets.Launcher("kd.cmd"), []byte("\n"), []byte("\r\n")),
		"kd-resolve.ps1": assets.Launcher("kd-resolve.ps1"),
	}
	for _, name := range []string{"kd", "kd.cmd", "kd-resolve.ps1"} {
		abs := filepath.Join(dir, name)
		old, err := os.ReadFile(abs)
		if err == nil && bytes.Equal(old, files[name]) {
			continue
		}
		if err := os.MkdirAll(dir, 0o755); err != nil {
			return err
		}
		if err := os.WriteFile(abs, files[name], 0o755); err != nil {
			return err
		}
		action := "written"
		if err != nil {
			action = "created"
		}
		r.changed(action, cfg.Rel(abs))
	}
	if err := ensureLines(cfg, r, filepath.Join(cfg.Root, ".gitattributes"), []string{
		Launcher + " text eol=lf", Launcher + ".cmd text eol=crlf",
	}); err != nil {
		return err
	}
	mode, _ := gitx.Run(cfg.Root, "ls-files", "-s", "--", Launcher)
	if !strings.HasPrefix(mode, "100755") {
		if _, err := gitx.Run(cfg.Root, "update-index", "--add", "--chmod=+x", "--", Launcher); err != nil {
			return err
		}
		r.changed("chmod+x", Launcher)
	}
	return nil
}

func githubActions(cfg *config.Config, r *Report) error {
	ref := "main"
	if cfg.KdVersion != "" {
		ref = "v" + cfg.KdVersion
	}
	text := "# kahdocs-managed: generated by `kd sync` ([integration].github_actions), do not edit.\n" +
		"name: kahdocs\n" +
		"on:\n  pull_request:\n" +
		"jobs:\n  check:\n" +
		"    uses: kahojin/kahdocs/.github/workflows/check.yml@" + ref + "\n" +
		"    with:\n      base: ${{ github.base_ref }}\n"
	return writeIfDifferent(r, cfg, filepath.Join(cfg.Root, ".github", "workflows", "kahdocs.yml"), []byte(text))
}

func skills(cfg *config.Config, r *Report) error {
	rep := placeholders(cfg)
	shipped := map[string]bool{}
	err := fs.WalkDir(assets.FS(), "skills", func(p string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() {
			return err
		}
		data, err := fs.ReadFile(assets.FS(), p)
		if err != nil {
			return err
		}
		rel := strings.TrimPrefix(p, "skills/")
		shipped[strings.Split(rel, "/")[0]] = true
		abs := filepath.Join(cfg.Root, ".claude", "skills", filepath.FromSlash(rel))
		return writeIfDifferent(r, cfg, abs, []byte(rep.Replace(string(data))))
	})
	if err != nil {
		return err
	}
	entries, _ := os.ReadDir(filepath.Join(cfg.Root, ".claude", "skills"))
	for _, e := range entries {
		if e.IsDir() && strings.HasPrefix(e.Name(), SkillPrefix) && !shipped[e.Name()] {
			r.Notices = append(r.Notices, fmt.Sprintf(".claude/skills/%s is no longer shipped by kd: remove it if unused", e.Name()))
		}
	}
	return nil
}

// settings adds the consent ask rules and the SessionStart sync hook to .claude/settings.json,
// leaving every other entry as it is.
func settings(cfg *config.Config, r *Report) error {
	abs := filepath.Join(cfg.Root, ".claude", "settings.json")
	doc := map[string]any{}
	if raw, err := os.ReadFile(abs); err == nil && len(bytes.TrimSpace(raw)) > 0 {
		if err := json.Unmarshal(raw, &doc); err != nil {
			r.Notices = append(r.Notices, fmt.Sprintf(".claude/settings.json is not valid JSON (%v): consent rules not installed", err))
			return nil
		}
	}
	perms, _ := doc["permissions"].(map[string]any)
	if perms == nil {
		perms = map[string]any{}
	}
	ask := toStrings(perms["ask"])
	for _, c := range ConsentCommands {
		rule := "Bash(" + c + ":*)"
		if !config.Has(ask, rule) {
			ask = append(ask, rule)
		}
	}
	perms["ask"] = ask
	doc["permissions"] = perms

	hooks, _ := doc["hooks"].(map[string]any)
	if hooks == nil {
		hooks = map[string]any{}
	}
	start, _ := hooks["SessionStart"].([]any)
	found := false
	for _, group := range start {
		g, _ := group.(map[string]any)
		inner, _ := g["hooks"].([]any)
		for _, h := range inner {
			hm, _ := h.(map[string]any)
			if hm == nil {
				continue
			}
			cmd := fmt.Sprint(hm["command"])
			if strings.HasPrefix(cmd, "kd sync") || strings.Contains(cmd, Launcher+"\" sync") {
				hm["command"] = sessionCommand // older entries move to the launcher
				found = true
			}
		}
	}
	if !found {
		start = append(start, map[string]any{"hooks": []any{map[string]any{"type": "command", "command": sessionCommand}}})
	}
	hooks["SessionStart"] = start
	doc["hooks"] = hooks

	out, err := json.MarshalIndent(doc, "", "  ")
	if err != nil {
		return err
	}
	return writeIfDifferent(r, cfg, abs, append(out, '\n'))
}

// ConsentRulesMissing lists the ask rules absent from .claude/settings.json.
func ConsentRulesMissing(cfg *config.Config) []string {
	raw, err := os.ReadFile(filepath.Join(cfg.Root, ".claude", "settings.json"))
	doc := map[string]any{}
	if err == nil {
		_ = json.Unmarshal(raw, &doc)
	}
	perms, _ := doc["permissions"].(map[string]any)
	ask := toStrings(perms["ask"])
	var missing []string
	for _, c := range ConsentCommands {
		if rule := "Bash(" + c + ":*)"; !config.Has(ask, rule) {
			missing = append(missing, rule)
		}
	}
	return missing
}

func toStrings(v any) []string {
	list, _ := v.([]any)
	var out []string
	for _, x := range list {
		if s, ok := x.(string); ok {
			out = append(out, s)
		}
	}
	return out
}

// ensureLines appends missing lines to a text file.
func ensureLines(cfg *config.Config, r *Report, abs string, lines []string) error {
	raw, err := os.ReadFile(abs)
	text := strings.ReplaceAll(string(raw), "\r\n", "\n")
	existing := map[string]bool{}
	for _, l := range strings.Split(text, "\n") {
		existing[strings.TrimSpace(l)] = true
	}
	var add []string
	for _, l := range lines {
		if !existing[l] {
			add = append(add, l)
		}
	}
	if len(add) == 0 {
		return nil
	}
	if text != "" && !strings.HasSuffix(text, "\n") {
		text += "\n"
	}
	text += strings.Join(add, "\n") + "\n"
	action := "written"
	if err != nil {
		action = "created"
	}
	if err := os.WriteFile(abs, []byte(text), 0o644); err != nil {
		return err
	}
	r.changed(action, cfg.Rel(abs))
	return nil
}

func gitignore(cfg *config.Config, r *Report) error {
	if !cfg.Integration.Claude {
		return nil
	}
	pattern := "/" + path.Join(strings.Trim(cfg.Rules.OutputDir, "/"), cfg.Rules.FilePrefix+"*")
	return ensureLines(cfg, r, filepath.Join(cfg.Root, ".gitignore"), []string{"# kd: generated rules (kd sync)", pattern})
}

func gitattributes(cfg *config.Config, r *Report) error {
	return ensureLines(cfg, r, filepath.Join(cfg.Root, ".gitattributes"), []string{cfg.DocsRootRel() + "/**/*.md merge=" + MergeDriver})
}

func mergeDriverConfig(cfg *config.Config, r *Report) error {
	want := map[string]string{
		"merge." + MergeDriver + ".name":   "Kahdocs: three-way merge, union of history entries",
		"merge." + MergeDriver + ".driver": "sh " + Launcher + " merge-driver %O %A %B %P",
	}
	keys := make([]string, 0, len(want))
	for k := range want {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	for _, k := range keys {
		cur, _ := gitx.Run(cfg.Root, "config", "--local", "--get", k)
		if strings.TrimSpace(cur) == want[k] {
			continue
		}
		if _, err := gitx.Run(cfg.Root, "config", "--local", k, want[k]); err != nil {
			return err
		}
		r.changed("config", ".git/config "+k)
	}
	return nil
}

func commitHook(cfg *config.Config, r *Report) error {
	gitDir, err := gitx.GitDir(cfg.Root)
	if err != nil {
		return err
	}
	hooksDir := filepath.Join(gitDir, "hooks")
	if out, err := gitx.Run(cfg.Root, "config", "--get", "core.hooksPath"); err == nil && strings.TrimSpace(out) != "" {
		hooksDir = strings.TrimSpace(out)
		if !filepath.IsAbs(hooksDir) {
			hooksDir = filepath.Join(cfg.Root, hooksDir)
		}
	}
	abs := filepath.Join(hooksDir, "prepare-commit-msg")
	script := "#!/bin/sh\n" + hookMarker + ": adds Decisions: and Approved-by: trailers; never blocks a commit\n" +
		"root=$(git rev-parse --show-toplevel) || exit 0\n" +
		"[ -f \"$root/" + Launcher + "\" ] || exit 0\n" +
		"sh \"$root/" + Launcher + "\" hook prepare-commit-msg \"$@\" || true\n"
	if raw, err := os.ReadFile(abs); err == nil {
		if !strings.Contains(string(raw), hookMarker) {
			r.Notices = append(r.Notices, fmt.Sprintf("%s exists and is not managed by kd: add `kd hook prepare-commit-msg \"$@\"` to it", abs))
			return nil
		}
		if string(raw) == script {
			return nil
		}
	}
	if err := os.MkdirAll(hooksDir, 0o755); err != nil {
		return err
	}
	if err := os.WriteFile(abs, []byte(script), 0o755); err != nil {
		return err
	}
	r.changed("hook", abs)
	return nil
}
