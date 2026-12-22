package main

import (
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/alecthomas/kong"
	"github.com/zon/specs/internal/gitops"
	"github.com/zon/specs/internal/review"
	"github.com/zon/specs/internal/source"
	"github.com/zon/specs/internal/spec"
	"github.com/zon/specs/internal/update"
)

// version is the CLI version. Set it at build time with
// -ldflags "-X main.version=...".
var version = "dev"

// defaultSourceURL is the repository the CLI reads when neither a
// --source flag nor ZPECS_SOURCE names another source.
const defaultSourceURL = "https://github.com/zon/specs"

// cliVars feeds kong's ${...} interpolation in the grammar.
var cliVars = kong.Vars{
	"version":        version,
	"default_source": defaultSourceURL,
	"default_branch": gitops.DefaultBranch,
}

// cli is the kong grammar for the whole application.
type cli struct {
	Version kong.VersionFlag `name:"version" help:"Print version information and quit"`
	Update  updateCmd        `cmd:"" help:"renders skills, agents, and docs"`
	Review  reviewCmd        `cmd:"" help:"works with a review.html report"`
	Convert convertCmd       `cmd:"" help:"turns a spec markdown file into JSON"`
}

// updateCmd is the kong grammar for `zpecs update`.
type updateCmd struct {
	Scope         source.Scope `arg:"" default:"all" help:"render skills, agents, and docs, or one of them"`
	Agents        bool         `name:"agents" default:"false" help:"also render agents in a full update"`
	Orchestration bool         `name:"orchestration" default:"false" help:"also render orchestration-only content"`
	Process       bool         `name:"process" default:"false" help:"also render process-only content"`
	Design        bool         `name:"design" default:"false" help:"also render design-only content"`
	Source        string       `name:"source" env:"ZPECS_SOURCE" default:"${default_source}" help:"read definitions from a local directory, or clone it if it is a git repository"`
	Branch        string       `name:"branch" default:"${default_branch}" help:"branch to read from a remote source"`
	Target        string       `name:"target" enum:"claude,opencode" default:"opencode" help:"render for claude or opencode"`
}

// options resolves the parsed flags into update options.
func (u *updateCmd) options() update.Options {
	return update.Options{Scope: u.Scope, Agents: u.Agents, Orchestration: u.Orchestration, Process: u.Process, Design: u.Design, Source: u.Source, Branch: u.Branch, Target: u.Target}
}

func (u *updateCmd) Run() error {
	return update.Run(u.options())
}

// reviewCmd is the kong grammar for `zpecs review`.
type reviewCmd struct {
	List reviewListCmd `cmd:"" help:"list review comments and their mark state"`
	Get  reviewGetCmd  `cmd:"" help:"get one review comment in full"`
	Fix  reviewFixCmd  `cmd:"" help:"mark a review comment fixed"`
}

// reviewListCmd is the kong grammar for `zpecs review list`.
type reviewListCmd struct {
	Report   string          `arg:"" optional:"" default:"review.html" help:"path to the review report"`
	Severity review.Severity `name:"severity" enum:"critical,high,medium,low" default:"low" help:"show comments at this severity or higher"`
	Mark     review.Mark     `name:"mark" enum:"open,fixed,ignored,all" default:"open" help:"show only comments in this mark state"`
}

func (r *reviewListCmd) Run() error {
	return review.List(os.Stdout, r.Report, r.Severity, r.Mark)
}

// reviewGetCmd is the kong grammar for `zpecs review get`.
type reviewGetCmd struct {
	MarkID string `arg:"" help:"full mark id of the comment"`
	Report string `arg:"" optional:"" default:"review.html" help:"path to the review report"`
}

func (r *reviewGetCmd) Run() error {
	return review.Get(os.Stdout, r.Report, r.MarkID)
}

// reviewFixCmd is the kong grammar for `zpecs review fix`.
type reviewFixCmd struct {
	MarkID string `arg:"" help:"full mark id of the comment"`
	Report string `arg:"" optional:"" default:"review.html" help:"path to the review report"`
}

func (r *reviewFixCmd) Run() error {
	changed, err := review.MarkFixed(r.Report, r.MarkID)
	if err != nil {
		return err
	}
	if changed {
		fmt.Printf("%s marked fixed\n", r.MarkID)
	} else {
		fmt.Printf("%s already fixed\n", r.MarkID)
	}
	return nil
}

// convertCmd is the kong grammar for `zpecs convert`.
type convertCmd struct {
	Path string `arg:"" help:"path to a spec markdown file"`
}

func (c *convertCmd) Run() error {
	return spec.Convert(c.Path, os.Stdout)
}

// usageText returns the help kong generates for the whole application.
// The --help hook prints it and calls Exit. Here Exit is a no-op, so
// Parse continues and fails on the missing command.
func usageText() string {
	var sb strings.Builder
	var c cli
	parser, err := kong.New(&c, cliVars, kong.Writers(&sb, &sb), kong.Exit(func(int) {}))
	if err != nil {
		return ""
	}
	_, _ = parser.Parse([]string{"--help"})
	return sb.String()
}

func main() {
	if err := run(os.Args[1:]); err != nil {
		printError(err)
		os.Exit(1)
	}
}

// printError writes err to stderr, then the usage text for parse errors.
func printError(err error) {
	fmt.Fprintln(os.Stderr, "zpecs:", err)
	var parseErr *kong.ParseError
	if errors.As(err, &parseErr) {
		fmt.Fprintln(os.Stderr)
		fmt.Fprint(os.Stderr, usageText())
	}
}

func run(args []string) error {
	if len(args) == 0 {
		fmt.Print(usageText())
		return nil
	}
	var c cli
	parser, err := kong.New(&c, cliVars)
	if err != nil {
		return err
	}
	ctx, err := parser.Parse(args)
	if err != nil {
		return err
	}
	return ctx.Run()
}
