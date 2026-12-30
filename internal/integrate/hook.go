package integrate

import (
	"sort"
	"strings"

	"github.com/kahojin/kahdocs/internal/config"
	"github.com/kahojin/kahdocs/internal/gitx"
	"github.com/kahojin/kahdocs/internal/index"
)

// Trailers computes the Decisions: and Approved-by: trailers for the staged decision changes.
func Trailers(cfg *config.Config) ([]string, error) {
	dirRel := cfg.Rel(cfg.DecisionDir())
	out, err := gitx.Run(cfg.Root, "diff", "--cached", "--name-only", "--no-renames", "--", dirRel)
	if err != nil {
		return nil, err
	}
	var before, after []string
	for _, f := range strings.Split(strings.TrimSpace(out), "\n") {
		if strings.HasSuffix(f, ".md") {
			before = append(before, "HEAD:"+f)
			after = append(after, ":"+f)
		}
	}
	parse := func(specs []string) (map[string]*index.Document, error) {
		res := map[string]*index.Document{}
		if len(specs) == 0 {
			return res, nil
		}
		blobs, err := gitx.CatFiles(cfg.Root, specs)
		if err != nil {
			return nil, err
		}
		for spec, data := range blobs {
			_, p, _ := strings.Cut(spec, ":")
			if d := index.Parse(cfg, cfg.Abs(p), p, string(data)); d != nil && d.Header != nil && d.ID() != "" {
				res[d.ID()] = d
			}
		}
		return res, nil
	}
	old := map[string]*index.Document{}
	if gitx.HasHead(cfg.Root) {
		if old, err = parse(before); err != nil {
			return nil, err
		}
	}
	cur, err := parse(after)
	if err != nil {
		return nil, err
	}
	var ids []string
	approvals := map[string][]string{}
	for id, d := range cur {
		st := d.Header.Text("status")
		o, existed := old[id]
		if existed && o.Header.Text("status") == st {
			continue
		}
		ids = append(ids, id)
		if config.Has(cfg.Decision.ConsentRequired, st) {
			who := d.Header.Text("approved_by")
			if who == "" {
				who = "unknown"
			}
			approvals[who] = append(approvals[who], id)
		}
	}
	if len(ids) == 0 {
		return nil, nil
	}
	sort.Strings(ids)
	trailers := []string{"Decisions: " + strings.Join(ids, " ")}
	var who []string
	for w := range approvals {
		who = append(who, w)
	}
	sort.Strings(who)
	for _, w := range who {
		list := approvals[w]
		sort.Strings(list)
		trailers = append(trailers, "Approved-by: "+w+" ("+strings.Join(list, " ")+")")
	}
	return trailers, nil
}

// PrepareCommitMsg adds the trailers to the commit message file.
func PrepareCommitMsg(cfg *config.Config, msgFile string) error {
	trailers, err := Trailers(cfg)
	if err != nil || len(trailers) == 0 {
		return err
	}
	args := []string{"interpret-trailers", "--in-place", "--if-exists", "addIfDifferent"}
	for _, t := range trailers {
		args = append(args, "--trailer", t)
	}
	_, err = gitx.Run(cfg.Root, append(args, msgFile)...)
	return err
}
