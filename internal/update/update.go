package update

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/zon/specs/internal/agentsmd"
	"github.com/zon/specs/internal/gitops"
	"github.com/zon/specs/internal/render"
	"github.com/zon/specs/internal/report"
	"github.com/zon/specs/internal/source"
	"github.com/zon/specs/internal/targetdir"
)

// agentsSectionFile is the source file that templates the AGENTS.md section.
var agentsSectionFile = filepath.Join("docs", "agents-section.md")

// Options selects what an update run renders: the scope of kinds to
// read, the source they come from, the target to write to, and whether
// a full update also renders agents and enables optional features.
type Options struct {
	Scope         source.Scope
	Agents        bool
	Orchestration bool
	Process       bool
	Design        bool
	Source        string
	Branch        string
	Target        string
}

// Run renders the selected kinds from the source into the target.
func Run(opts Options) error {
	root, err := gitops.Root()
	if err != nil {
		return err
	}
	sourceDir, sourceLabel, cleanup, err := resolveSource(opts.Source, opts.Branch)
	if err != nil {
		return err
	}
	defer cleanup()
	features, err := resolveFeatures(root, opts)
	if err != nil {
		return err
	}
	for _, p := range pairs(opts.Scope, opts.Target, opts.Agents) {
		if err := updatePair(root, sourceDir, sourceLabel, p, features); err != nil {
			return err
		}
	}
	if includesDocs(opts.Scope) {
		if err := writeAgentsSection(root, sourceDir, features); err != nil {
			return err
		}
	}
	return nil
}

// includesDocs reports whether a scope renders docs.
func includesDocs(s source.Scope) bool {
	return s == source.ScopeAll || s == source.ScopeDocs
}

// writeAgentsSection renders the source's AGENTS.md section template and
// writes it into the repository's AGENTS.md. A source without the template
// leaves AGENTS.md alone.
func writeAgentsSection(root, sourceDir string, features render.Features) error {
	path := filepath.Join(sourceDir, agentsSectionFile)
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return nil
	}
	section, err := render.File(path, features)
	if err != nil {
		return err
	}
	if strings.TrimSpace(section) == "" {
		return nil
	}
	return agentsmd.Update(root, section)
}

// resolveFeatures returns the features a run enables. It merges the
// flags the user passed with the features the docs manifest records, so
// a feature stays on once it records. Every feature defaults to off.
func resolveFeatures(root string, opts Options) (render.Features, error) {
	features := render.Enabled(opts.Orchestration, opts.Process, opts.Design)
	recorded, err := targetdir.Features(root, source.Docs)
	if err != nil {
		return nil, err
	}
	for _, name := range recorded {
		features[name] = true
	}
	return features, nil
}

// pair is one update run: the target to write to and the kinds it
// selects.
type pair struct {
	target string
	kinds  []source.Kind
}

// pairs selects the runs for a scope. Skills and agents write to the
// named target. Docs write to docs/zpecs. A full update only renders
// agents when agents is true; the agents scope always renders them.
func pairs(s source.Scope, targetName string, agents bool) []pair {
	switch s {
	case source.ScopeSkills:
		return []pair{{target: targetName, kinds: []source.Kind{source.Skill}}}
	case source.ScopeAgents:
		return []pair{{target: targetName, kinds: []source.Kind{source.Agent}}}
	case source.ScopeDocs:
		return []pair{{target: source.Docs, kinds: []source.Kind{source.Doc}}}
	}
	targetKinds := []source.Kind{source.Skill}
	if agents {
		targetKinds = append(targetKinds, source.Agent)
	}
	return []pair{
		{target: targetName, kinds: targetKinds},
		{target: source.Docs, kinds: []source.Kind{source.Doc}},
	}
}

// updatePair renders a pair's definitions into its target under root.
// It then reports the run.
func updatePair(root, sourceDir, sourceLabel string, p pair, features render.Features) error {
	defs, err := source.ReadKinds(p.kinds, sourceDir)
	if err != nil {
		return err
	}
	owned, err := targetdir.Owned(root, p.target)
	if err != nil {
		return err
	}
	defs, texts, err := renderDefs(defs, render.ForTarget(p.target, features))
	if err != nil {
		return err
	}
	if _, err := targetdir.RemoveStale(root, p.target, owned, defs, p.kinds...); err != nil {
		return err
	}
	content := func(d source.Definition) (string, error) { return texts[d], nil }
	if err := targetdir.WriteAll(root, p.target, defs, content, owned); err != nil {
		return err
	}
	if p.target == source.Docs {
		if err := targetdir.SaveManifest(root, p.target, owned, features.Names()); err != nil {
			return err
		}
	} else if err := targetdir.SaveOwned(root, p.target, owned); err != nil {
		return err
	}
	return report.Summary(p.kinds, p.target, sourceLabel, len(defs))
}

// renderDefs renders each definition with content and returns the ones
// whose rendered text is not blank, keyed by definition. A definition
// that renders to nothing is dropped, so the run neither writes it nor
// records it as owned, and a file it wrote before is removed as stale.
// An empty skill support file is kept, because copying it is the point.
func renderDefs(defs []source.Definition, content func(source.Definition) (string, error)) ([]source.Definition, map[source.Definition]string, error) {
	texts := make(map[source.Definition]string, len(defs))
	kept := make([]source.Definition, 0, len(defs))
	for _, d := range defs {
		text, err := content(d)
		if err != nil {
			return nil, nil, err
		}
		blank := strings.TrimSpace(text) == ""
		if blank && !(d.Kind == source.Skill && d.Rel != "") {
			continue
		}
		texts[d] = text
		kept = append(kept, d)
	}
	return kept, texts, nil
}

// resolveSource returns the directory the definitions come from, the
// label to report, and a cleanup func. A value with a scheme is a
// repository to clone from its named branch. Anything else is a local
// directory to read in place.
func resolveSource(source, branch string) (dir, label string, cleanup func(), err error) {
	if gitops.IsRemote(source) {
		dir, cleanup, err = gitops.Clone(source, branch)
		if err != nil {
			return "", "", nil, err
		}
		return dir, source, cleanup, nil
	}
	return source, source, func() {}, nil
}
