package main

import (
	"encoding/json"
	"errors"
	"io"
	"os"
	"os/exec"
	"path/filepath"
	"runtime"
	"strings"
	"testing"

	"github.com/alecthomas/kong"
	"github.com/stretchr/testify/require"
	"github.com/zon/specs/internal/review"
	"github.com/zon/specs/internal/source"
	"github.com/zon/specs/internal/spec"
	"github.com/zon/specs/internal/testutil"
	"github.com/zon/specs/internal/update"
)

// buildBinary builds the zpecs binary into dir and returns its path.
func buildBinary(t *testing.T, dir string) string {
	t.Helper()
	binary := filepath.Join(dir, "zpecs")
	if runtime.GOOS == "windows" {
		binary += ".exe"
	}
	build := exec.Command("go", "build", "-o", binary, ".")
	out, err := build.CombinedOutput()
	require.NoError(t, err, "go build failed\n%s", out)
	return binary
}

func TestBuildProducesRunnableCLIBinary(t *testing.T) {
	binary := buildBinary(t, t.TempDir())

	info, err := os.Stat(binary)
	require.NoError(t, err)
	if runtime.GOOS != "windows" {
		require.True(t, info.Mode().Perm()&0o111 != 0, "binary is not executable: %v", info.Mode())
	}

	cmd := exec.Command(binary)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "binary failed to run\n%s", out)
}

func TestBinaryPrintsVersion(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	out, err := exec.Command(binary, "--version").CombinedOutput()
	require.NoError(t, err, "zpecs --version failed\n%s", out)
	require.Equal(t, version, strings.TrimSpace(string(out)))
}

func TestVersionFileHoldsSemver(t *testing.T) {
	data, err := os.ReadFile(filepath.Join("..", "..", "VERSION"))
	require.NoError(t, err)
	require.Regexp(t, `^\d+\.\d+\.\d+$`, strings.TrimSpace(string(data)))
}

// parseUpdateArgs parses `update <args>` with the same kong grammar
// `run` uses. It returns the selected options.
func parseUpdateArgs(t *testing.T, args ...string) (update.Options, error) {
	t.Helper()
	var c cli
	parser, err := kong.New(&c, cliVars)
	require.NoError(t, err)
	if _, err := parser.Parse(append([]string{"update"}, args...)); err != nil {
		return update.Options{}, err
	}
	return c.Update.options(), nil
}

func TestParseUpdate(t *testing.T) {
	cases := []struct {
		name    string
		args    []string
		want    update.Options
		wantErr bool
	}{
		{name: "defaults", args: nil, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "all scope", args: []string{"all"}, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "scope", args: []string{"skills"}, want: update.Options{Scope: source.ScopeSkills, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "docs scope", args: []string{"docs"}, want: update.Options{Scope: source.ScopeDocs, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "agents", args: []string{"--agents"}, want: update.Options{Scope: source.ScopeAll, Agents: true, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "agents equals", args: []string{"--agents=true"}, want: update.Options{Scope: source.ScopeAll, Agents: true, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "agents false", args: []string{"--agents=false"}, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "orchestration", args: []string{"--orchestration"}, want: update.Options{Scope: source.ScopeAll, Orchestration: true, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "orchestration equals", args: []string{"--orchestration=true"}, want: update.Options{Scope: source.ScopeAll, Orchestration: true, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "orchestration false", args: []string{"--orchestration=false"}, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: defaultSourceURL, Branch: "main"}},
		{name: "claude target", args: []string{"--target", "claude"}, want: update.Options{Scope: source.ScopeAll, Target: source.Claude, Source: defaultSourceURL, Branch: "main"}},
		{name: "claude target equals", args: []string{"--target=claude"}, want: update.Options{Scope: source.ScopeAll, Target: source.Claude, Source: defaultSourceURL, Branch: "main"}},
		{name: "source", args: []string{"--source", "/tmp/src"}, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: "/tmp/src", Branch: "main"}},
		{name: "source equals", args: []string{"--source=/tmp/src"}, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: "/tmp/src", Branch: "main"}},
		{name: "branch", args: []string{"--branch", "experience"}, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: defaultSourceURL, Branch: "experience"}},
		{name: "branch equals", args: []string{"--branch=experience"}, want: update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: defaultSourceURL, Branch: "experience"}},
		{name: "all together", args: []string{"agents", "--agents", "--source", "/tmp/src", "--branch", "experience", "--target", "claude"}, want: update.Options{Scope: source.ScopeAgents, Agents: true, Target: source.Claude, Source: "/tmp/src", Branch: "experience"}},
		{name: "unknown scope", args: []string{"vscode"}, wantErr: true},
		{name: "unknown target", args: []string{"--target", "vscode"}, wantErr: true},
		{name: "missing target value", args: []string{"--target"}, wantErr: true},
		{name: "missing source value", args: []string{"--source"}, wantErr: true},
		{name: "missing branch value", args: []string{"--branch"}, wantErr: true},
		{name: "unknown flag", args: []string{"--force"}, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseUpdateArgs(t, tc.args...)
			require.Equal(t, tc.wantErr, err != nil)
			if err == nil {
				require.Equal(t, tc.want, got)
			}
		})
	}
}

// parseReviewArgs parses `review <args>` with the same kong grammar
// `run` uses. It returns the parsed command.
func parseReviewArgs(t *testing.T, args ...string) (reviewCmd, error) {
	t.Helper()
	var c cli
	parser, err := kong.New(&c, cliVars)
	require.NoError(t, err)
	if _, err := parser.Parse(append([]string{"review"}, args...)); err != nil {
		return reviewCmd{}, err
	}
	return c.Review, nil
}

func TestParseReview(t *testing.T) {
	low := review.SeverityLow
	cases := []struct {
		name    string
		args    []string
		want    reviewCmd
		wantErr bool
	}{
		{name: "list defaults", args: []string{"list"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: low, Mark: review.OpenMark}, Get: reviewGetCmd{Report: review.DefaultReport}, Fix: reviewFixCmd{Report: review.DefaultReport}}},
		{name: "list report", args: []string{"list", "other.html"}, want: reviewCmd{List: reviewListCmd{Report: "other.html", Severity: low, Mark: review.OpenMark}, Get: reviewGetCmd{Report: review.DefaultReport}, Fix: reviewFixCmd{Report: review.DefaultReport}}},
		{name: "list severity", args: []string{"list", "--severity", "high"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: review.SeverityHigh, Mark: review.OpenMark}, Get: reviewGetCmd{Report: review.DefaultReport}, Fix: reviewFixCmd{Report: review.DefaultReport}}},
		{name: "list severity equals", args: []string{"list", "--severity=critical"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: review.SeverityCritical, Mark: review.OpenMark}, Get: reviewGetCmd{Report: review.DefaultReport}, Fix: reviewFixCmd{Report: review.DefaultReport}}},
		{name: "list all marks", args: []string{"list", "--mark", "all"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: low, Mark: review.AllMarks}, Get: reviewGetCmd{Report: review.DefaultReport}, Fix: reviewFixCmd{Report: review.DefaultReport}}},
		{name: "get defaults", args: []string{"get", "id#0"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: low, Mark: review.OpenMark}, Get: reviewGetCmd{MarkID: "id#0", Report: review.DefaultReport}, Fix: reviewFixCmd{Report: review.DefaultReport}}},
		{name: "get report", args: []string{"get", "id#0", "other.html"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: low, Mark: review.OpenMark}, Get: reviewGetCmd{MarkID: "id#0", Report: "other.html"}, Fix: reviewFixCmd{Report: review.DefaultReport}}},
		{name: "fix defaults", args: []string{"fix", "id#0"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: low, Mark: review.OpenMark}, Get: reviewGetCmd{Report: review.DefaultReport}, Fix: reviewFixCmd{MarkID: "id#0", Report: review.DefaultReport}}},
		{name: "fix report", args: []string{"fix", "id#0", "other.html"}, want: reviewCmd{List: reviewListCmd{Report: review.DefaultReport, Severity: low, Mark: review.OpenMark}, Get: reviewGetCmd{Report: review.DefaultReport}, Fix: reviewFixCmd{MarkID: "id#0", Report: "other.html"}}},
		{name: "missing command", args: nil, wantErr: true},
		{name: "old scope", args: []string{"code"}, wantErr: true},
		{name: "fix missing id", args: []string{"fix"}, wantErr: true},
		{name: "get missing id", args: []string{"get"}, wantErr: true},
		{name: "list extra argument", args: []string{"list", "a.html", "b.html"}, wantErr: true},
		{name: "invalid severity", args: []string{"list", "--severity", "urgent"}, wantErr: true},
		{name: "missing severity value", args: []string{"list", "--severity"}, wantErr: true},
		{name: "invalid mark", args: []string{"list", "--mark", "stale"}, wantErr: true},
		{name: "unknown flag", args: []string{"list", "--force"}, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			got, err := parseReviewArgs(t, tc.args...)
			require.Equal(t, tc.wantErr, err != nil)
			if err == nil {
				require.Equal(t, tc.want, got)
			}
		})
	}
}

func TestParseUpdateEnvOverridesDefault(t *testing.T) {
	t.Setenv("ZPECS_SOURCE", "/env/src")
	got, err := parseUpdateArgs(t)
	require.NoError(t, err)
	want := update.Options{Scope: source.ScopeAll, Target: source.Opencode, Source: "/env/src", Branch: "main"}
	require.Equal(t, want, got)
}

func TestRunRecognizesCommands(t *testing.T) {
	repo := testutil.GitRepo(t, nil)
	writeReviewReport(t, repo)
	t.Chdir(repo)
	t.Setenv("ZPECS_SOURCE", gitCloneSource(t))
	sourceDir := t.TempDir()
	cases := []struct {
		name    string
		args    []string
		wantErr bool
	}{
		{name: "no args", args: nil},
		{name: "update", args: []string{"update"}},
		{name: "update skills", args: []string{"update", "skills"}},
		{name: "update agents", args: []string{"update", "agents"}},
		{name: "update with target", args: []string{"update", "--target", "claude"}},
		{name: "update with source", args: []string{"update", "skills", "--source", sourceDir}},
		{name: "update with branch", args: []string{"update", "skills", "--branch", "main"}},
		{name: "unknown command", args: []string{"install"}, wantErr: true},
		{name: "update docs", args: []string{"update", "docs"}},
		{name: "unknown scope", args: []string{"update", "vscode"}, wantErr: true},
		{name: "too many arguments", args: []string{"update", "skills", "agents"}, wantErr: true},
		{name: "invalid target", args: []string{"update", "--target", "vscode"}, wantErr: true},
		{name: "unknown flag", args: []string{"update", "--force"}, wantErr: true},
		{name: "missing source", args: []string{"update", "--source", "/tmp/nope/does-not-exist"}, wantErr: true},
		{name: "review list", args: []string{"review", "list"}},
		{name: "review list report", args: []string{"review", "list", "review.html"}},
		{name: "review list severity", args: []string{"review", "list", "--severity", "high"}},
		{name: "review list invalid severity", args: []string{"review", "list", "--severity", "urgent"}, wantErr: true},
		{name: "review list all marks", args: []string{"review", "list", "--mark", "all"}},
		{name: "review list invalid mark", args: []string{"review", "list", "--mark", "stale"}, wantErr: true},
		{name: "review get", args: []string{"review", "get", "11111111-1111-1111-1111-111111111111#0"}},
		{name: "review get missing id", args: []string{"review", "get"}, wantErr: true},
		{name: "review fix", args: []string{"review", "fix", "11111111-1111-1111-1111-111111111111#0"}},
		{name: "review missing command", args: []string{"review"}, wantErr: true},
		{name: "review old scope", args: []string{"review", "code"}, wantErr: true},
		{name: "review fix missing id", args: []string{"review", "fix"}, wantErr: true},
		{name: "review list missing report", args: []string{"review", "list", "missing.html"}, wantErr: true},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			err := run(tc.args)
			require.Equal(t, tc.wantErr, err != nil)
		})
	}
}

func TestPrintErrorShowsUsageForParseErrors(t *testing.T) {
	var c cli
	parser, err := kong.New(&c, cliVars)
	require.NoError(t, err)
	_, parseErr := parser.Parse([]string{"update", "--target", "vscode"})
	require.Error(t, parseErr)

	stderr := captureStderr(t)
	printError(parseErr)
	out := string(stderr())
	require.Contains(t, out, "Usage:")
}

func TestPrintErrorOmitsUsageForRuntimeErrors(t *testing.T) {
	stderr := captureStderr(t)
	printError(errors.New("update outside a repository"))
	out := string(stderr())
	require.NotContains(t, out, "Usage:")
}

func TestBinaryRunsEachUpdateCommand(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	repoDir := testutil.GitRepo(t, nil)
	sourceDir := t.TempDir()
	src := gitCloneSource(t)
	cases := []struct {
		args []string
	}{
		{args: []string{"update"}},
		{args: []string{"update", "skills"}},
		{args: []string{"update", "agents"}},
		{args: []string{"update", "docs"}},
		{args: []string{"update", "--target", "claude"}},
		{args: []string{"update", "--source", sourceDir, "skills"}},
	}

	for _, tc := range cases {
		cmd := exec.Command(binary, tc.args...)
		cmd.Dir = repoDir
		cmd.Env = append(os.Environ(), "ZPECS_SOURCE="+src)
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "zpecs %v failed\n%s", tc.args, out)
	}
}

func TestUpdateHelpListsOrchestrationFlag(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	out, err := exec.Command(binary, "update", "--help").CombinedOutput()
	require.NoError(t, err, "zpecs update --help failed\n%s", out)
	require.Contains(t, string(out), "--orchestration")
}

func TestUpdateHelpListsProcessFlag(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	out, err := exec.Command(binary, "update", "--help").CombinedOutput()
	require.NoError(t, err, "zpecs update --help failed\n%s", out)
	require.Contains(t, string(out), "--process")
}

func TestUpdateHelpListsDesignFlag(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	out, err := exec.Command(binary, "update", "--help").CombinedOutput()
	require.NoError(t, err, "zpecs update --help failed\n%s", out)
	require.Contains(t, string(out), "--design")
}

func TestUpdateHelpListsBranchFlag(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	out, err := exec.Command(binary, "update", "--help").CombinedOutput()
	require.NoError(t, err, "zpecs update --help failed\n%s", out)
	require.Contains(t, string(out), "--branch")
}

// TestDocsDocumentOrchestrationFlag checks that the user-facing docs
// describe the --orchestration flag and state it is off by default.
func TestDocsDocumentOrchestrationFlag(t *testing.T) {
	paths := []string{
		filepath.Join("..", "..", "README.md"),
		filepath.Join("..", "..", "docs", "cli", "README.md"),
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			text := strings.ToLower(string(data))
			require.Contains(t, text, "--orchestration")
			require.Contains(t, text, "off by default")
		})
	}
}

// TestDocsDocumentProcessFlag checks that the user-facing docs describe the
// --process flag and state it is off by default.
func TestDocsDocumentProcessFlag(t *testing.T) {
	paths := []string{
		filepath.Join("..", "..", "README.md"),
		filepath.Join("..", "..", "docs", "cli", "README.md"),
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			text := strings.ToLower(string(data))
			require.Contains(t, text, "--process")
			require.Contains(t, text, "off by default")
		})
	}
}

// TestDocsDocumentDesignFlag checks that the user-facing docs describe the
// --design flag and state it is off by default.
func TestDocsDocumentDesignFlag(t *testing.T) {
	paths := []string{
		filepath.Join("..", "..", "README.md"),
		filepath.Join("..", "..", "docs", "cli", "README.md"),
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			text := strings.ToLower(string(data))
			require.Contains(t, text, "--design")
			require.Contains(t, text, "off by default")
		})
	}
}

// TestDocsDocumentRecordedFeatures checks that the user-facing docs
// describe that a docs run records the features it enables.
func TestDocsDocumentRecordedFeatures(t *testing.T) {
	paths := []string{
		filepath.Join("..", "..", "README.md"),
		filepath.Join("..", "..", "docs", "cli", "README.md"),
	}
	for _, path := range paths {
		t.Run(path, func(t *testing.T) {
			data, err := os.ReadFile(path)
			require.NoError(t, err)
			text := strings.ToLower(string(data))
			require.Contains(t, text, "--orchestration")
			require.Contains(t, text, "record")
		})
	}
}

func TestBinaryRejectsUnknownCommand(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	cmd := exec.Command(binary, "install")
	require.Error(t, cmd.Run())
}

func TestBinaryRunsReviewCommands(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	repoDir := testutil.GitRepo(t, nil)
	writeReviewReport(t, repoDir)

	list := exec.Command(binary, "review", "list")
	list.Dir = repoDir
	out, err := list.CombinedOutput()
	require.NoError(t, err, "zpecs review list failed\n%s", out)
	var open struct {
		Mark     string `json:"mark"`
		Comments []struct {
			Mark string `json:"mark"`
		} `json:"comments"`
		Summary struct {
			Open    int `json:"open"`
			Fixed   int `json:"fixed"`
			Ignored int `json:"ignored"`
		} `json:"summary"`
	}
	require.NoError(t, json.Unmarshal(out, &open), string(out))
	require.Equal(t, "open", open.Mark)
	require.Len(t, open.Comments, 1)
	require.Equal(t, "open", open.Comments[0].Mark)
	require.Equal(t, 1, open.Summary.Open)
	require.Equal(t, 0, open.Summary.Fixed)
	require.Equal(t, 0, open.Summary.Ignored)

	all := exec.Command(binary, "review", "list", "--mark", "all")
	all.Dir = repoDir
	out, err = all.CombinedOutput()
	require.NoError(t, err, "zpecs review list --mark all failed\n%s", out)
	var every struct {
		Comments []struct {
			Mark string `json:"mark"`
		} `json:"comments"`
		Summary struct {
			Open    int `json:"open"`
			Fixed   int `json:"fixed"`
			Ignored int `json:"ignored"`
		} `json:"summary"`
	}
	require.NoError(t, json.Unmarshal(out, &every), string(out))
	require.Len(t, every.Comments, 3)
	require.Equal(t, 1, every.Summary.Open)
	require.Equal(t, 1, every.Summary.Fixed)
	require.Equal(t, 1, every.Summary.Ignored)

	high := exec.Command(binary, "review", "list", "--severity", "high")
	high.Dir = repoDir
	out, err = high.CombinedOutput()
	require.NoError(t, err, "zpecs review list --severity high failed\n%s", out)
	var filtered struct {
		Severity string `json:"severity"`
		Comments []struct {
			Mark     string `json:"mark"`
			Severity string `json:"severity"`
		} `json:"comments"`
		Summary struct {
			Fixed int `json:"fixed"`
		} `json:"summary"`
	}
	require.NoError(t, json.Unmarshal(out, &filtered), string(out))
	require.Equal(t, "high", filtered.Severity)
	require.Len(t, filtered.Comments, 1)
	require.Equal(t, "open", filtered.Comments[0].Mark)
	require.Equal(t, "high", filtered.Comments[0].Severity)
	require.Equal(t, 0, filtered.Summary.Fixed)

	const markID = "11111111-1111-1111-1111-111111111111#0"

	get := exec.Command(binary, "review", "get", markID)
	get.Dir = repoDir
	out, err = get.CombinedOutput()
	require.NoError(t, err, "zpecs review get failed\n%s", out)
	var one struct {
		Mark         string `json:"mark"`
		Body         string `json:"body"`
		ExistingCode string `json:"existing_code"`
		Suggestion   string `json:"suggestion"`
	}
	require.NoError(t, json.Unmarshal(out, &one), string(out))
	require.Equal(t, "open", one.Mark)
	require.Equal(t, "Guard the <nil> case & retry.", one.Body)
	require.NotEmpty(t, one.ExistingCode)
	require.NotEmpty(t, one.Suggestion)

	fix := exec.Command(binary, "review", "fix", markID, "review.html")
	fix.Dir = repoDir
	out, err = fix.CombinedOutput()
	require.NoError(t, err, "zpecs review fix failed\n%s", out)
	require.Contains(t, string(out), markID+" marked fixed")

	data, err := os.ReadFile(filepath.Join(repoDir, "review.html"))
	require.NoError(t, err)
	require.Contains(t, string(data), `data-mark-id="`+markID+`" hidden data-mark="fixed">`)

	again := exec.Command(binary, "review", "fix", markID)
	again.Dir = repoDir
	out, err = again.CombinedOutput()
	require.NoError(t, err, "second zpecs review fix failed\n%s", out)
	require.Contains(t, string(out), markID+" already fixed")
}

func TestBinaryRejectsOldReviewScope(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	cmd := exec.Command(binary, "review", "code")
	require.Error(t, cmd.Run())
}

// writeReviewReport copies the review fixture to review.html under dir.
func writeReviewReport(t *testing.T, dir string) {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("..", "..", "internal", "review", "testdata", "report.html"))
	require.NoError(t, err)
	require.NoError(t, os.WriteFile(filepath.Join(dir, "review.html"), data, 0o644))
}

// gitCloneSource returns a temp git repository seeded with source files.
func gitCloneSource(t *testing.T) string {
	t.Helper()
	return testutil.GitRepo(t, map[string]string{
		filepath.Join("skills", "prose-editor", "SKILL.md"): "# prose-editor\n",
		filepath.Join("agents", "code-architect.md"):        "---\nname: code-architect\n---\n\nArchitect code.\n",
		filepath.Join("docs", "zpecs", "prose.md"):          "# Prose guidelines\n",
	})
}

func TestBinaryReadsFromDefaultSource(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	work := testutil.GitRepo(t, nil)
	cmd := exec.Command(binary, "update")
	cmd.Dir = work
	cmd.Env = append(os.Environ(), "ZPECS_SOURCE="+gitCloneSource(t))
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "zpecs update failed\n%s", out)
	_, err = os.Stat(filepath.Join(work, ".opencode", "skills", "prose-editor", "SKILL.md"))
	require.NoError(t, err)
}

func TestBinaryReadsFromNamedBranch(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	work := testutil.GitRepo(t, nil)
	src := gitCloneSource(t)
	runGit := func(args ...string) {
		t.Helper()
		cmd := exec.Command("git", args...)
		cmd.Dir = src
		out, err := cmd.CombinedOutput()
		require.NoError(t, err, "git %v\n%s", args, out)
	}
	runGit("checkout", "-qb", "experience")
	require.NoError(t, os.MkdirAll(filepath.Join(src, "skills", "branch-only"), 0o755))
	require.NoError(t, os.WriteFile(filepath.Join(src, "skills", "branch-only", "SKILL.md"), []byte("# branch-only\n"), 0o644))
	runGit("add", "-A")
	runGit("commit", "-qm", "experience")

	cmd := exec.Command(binary, "update", "skills", "--source", "file://"+src, "--branch", "experience")
	cmd.Dir = work
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "zpecs update failed\n%s", out)
	_, err = os.Stat(filepath.Join(work, ".opencode", "skills", "branch-only", "SKILL.md"))
	require.NoError(t, err)
}

func TestConvertPrintsTheSpecAsJSON(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "spec", "testdata", "convert.md")

	stdout := captureStdout(t)
	require.NoError(t, run([]string{"convert", path}))
	out := stdout()

	var doc spec.Document
	require.NoError(t, json.Unmarshal(out, &doc), "convert output is not one JSON object\n%s", out)
	require.NotEmpty(t, doc.Title)
	require.NotEmpty(t, doc.Purpose)
	require.NotEmpty(t, doc.Requirements)
}

func TestConvertErrorsOnMissingFile(t *testing.T) {
	stdout := captureStdout(t)
	err := run([]string{"convert", filepath.Join(t.TempDir(), "missing.md")})
	require.Error(t, err)
	out := stdout()
	require.Empty(t, out)
}

func TestConvertErrorsOnFileWithoutTopLevelHeading(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "spec", "testdata", "no-title.md")

	require.Error(t, run([]string{"convert", path}))
}

func TestConvertErrorsOnRequirementWithoutName(t *testing.T) {
	path := filepath.Join("..", "..", "internal", "spec", "testdata", "requirement-without-name.md")

	require.Error(t, run([]string{"convert", path}))
}

func TestBinaryConvertPrintsTheSpecAsJSON(t *testing.T) {
	binary := buildBinary(t, t.TempDir())
	path, err := filepath.Abs(filepath.Join("..", "..", "internal", "spec", "testdata", "convert.md"))
	require.NoError(t, err)

	cmd := exec.Command(binary, "convert", path)
	out, err := cmd.CombinedOutput()
	require.NoError(t, err, "zpecs convert failed\n%s", out)

	var doc spec.Document
	require.NoError(t, json.Unmarshal(out, &doc), "convert output is not one JSON object\n%s", out)
	require.NotEmpty(t, doc.Title)
	require.NotEmpty(t, doc.Purpose)
	require.NotEmpty(t, doc.Requirements)
}

// captureStdout redirects os.Stdout the way capture does.
func captureStdout(t *testing.T) func() []byte {
	t.Helper()
	return capture(t, os.Stdout, func(f *os.File) { os.Stdout = f })
}

// captureStderr redirects os.Stderr the same way captureStdout does.
func captureStderr(t *testing.T) func() []byte {
	t.Helper()
	return capture(t, os.Stderr, func(f *os.File) { os.Stderr = f })
}

// capture redirects a process stream to a pipe. The returned func reads
// everything written during the capture.
func capture(t *testing.T, old *os.File, set func(*os.File)) func() []byte {
	t.Helper()
	r, w, err := os.Pipe()
	require.NoError(t, err)
	set(w)
	t.Cleanup(func() {
		set(old)
		_ = w.Close()
		_ = r.Close()
	})
	return func() []byte {
		t.Helper()
		_ = w.Close()
		out, err := io.ReadAll(r)
		require.NoError(t, err)
		return out
	}
}
