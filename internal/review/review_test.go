package review

import (
	"bytes"
	"encoding/json"
	"os"
	"path/filepath"
	"strings"
	"testing"

	"github.com/stretchr/testify/require"
)

const (
	openID    = "11111111-1111-1111-1111-111111111111#0"
	fixedID   = "11111111-1111-1111-1111-111111111111#1"
	ignoredID = "22222222-2222-2222-2222-222222222222#0"
)

// fixture returns the path to a copy of the report fixture.
func fixture(t *testing.T) string {
	t.Helper()
	data, err := os.ReadFile(filepath.Join("testdata", "report.html"))
	require.NoError(t, err)
	path := filepath.Join(t.TempDir(), "review.html")
	require.NoError(t, os.WriteFile(path, data, 0o644))
	return path
}

// writeReport writes a report to a temp path and returns it.
func writeReport(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "review.html")
	require.NoError(t, os.WriteFile(path, []byte(content), 0o644))
	return path
}

func readFile(t *testing.T, path string) string {
	t.Helper()
	data, err := os.ReadFile(path)
	require.NoError(t, err)
	return string(data)
}

func TestListPrintsOpenCommentsByDefault(t *testing.T) {
	var out bytes.Buffer
	path := fixture(t)

	require.NoError(t, List(&out, path, SeverityLow, OpenMark))

	var got listing
	require.NoError(t, json.Unmarshal(out.Bytes(), &got), out.String())
	require.Equal(t, listing{
		Report:   path,
		Severity: SeverityLow,
		Mark:     OpenMark,
		Comments: []comment{
			{Mark: "open", Severity: "high", Category: "bug", Path: "src/a.go", Lines: "L10-L12", MarkID: openID, Body: "Guard the <nil> case & retry."},
		},
		Summary: summary{Open: 1, OpenMediumOrHigher: 1},
	}, got)
}

func TestListSelectsMarkStates(t *testing.T) {
	path := fixture(t)
	cases := []struct {
		name string
		mark Mark
		want listing
	}{
		{
			name: "open",
			mark: OpenMark,
			want: listing{
				Mark: OpenMark,
				Comments: []comment{
					{Mark: "open", Severity: "high", Category: "bug", Path: "src/a.go", Lines: "L10-L12", MarkID: openID, Body: "Guard the <nil> case & retry."},
				},
				Summary: summary{Open: 1, OpenMediumOrHigher: 1},
			},
		},
		{
			name: "fixed",
			mark: FixedMark,
			want: listing{
				Mark: FixedMark,
				Comments: []comment{
					{Mark: "fixed", Severity: "medium", Category: "bug", Path: "src/a.go", Lines: "L20", MarkID: fixedID},
				},
				Summary: summary{Fixed: 1},
			},
		},
		{
			name: "ignored",
			mark: IgnoredMark,
			want: listing{
				Mark: IgnoredMark,
				Comments: []comment{
					{Mark: "ignored", Severity: "low", Category: "style", Path: "src/b.go", Lines: "L5", MarkID: ignoredID},
				},
				Summary: summary{Ignored: 1},
			},
		},
		{
			name: "all",
			mark: AllMarks,
			want: listing{
				Mark: AllMarks,
				Comments: []comment{
					{Mark: "open", Severity: "high", Category: "bug", Path: "src/a.go", Lines: "L10-L12", MarkID: openID, Body: "Guard the <nil> case & retry."},
					{Mark: "fixed", Severity: "medium", Category: "bug", Path: "src/a.go", Lines: "L20", MarkID: fixedID},
					{Mark: "ignored", Severity: "low", Category: "style", Path: "src/b.go", Lines: "L5", MarkID: ignoredID},
				},
				Summary: summary{Open: 1, OpenMediumOrHigher: 1, Fixed: 1, Ignored: 1},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, List(&out, path, SeverityLow, tc.mark))

			var got listing
			require.NoError(t, json.Unmarshal(out.Bytes(), &got), out.String())
			tc.want.Report = path
			tc.want.Severity = SeverityLow
			require.Equal(t, tc.want, got)
		})
	}
}

func TestListFiltersBySeverity(t *testing.T) {
	path := fixture(t)
	cases := []struct {
		name string
		min  Severity
		want listing
	}{
		{
			name: "medium",
			min:  SeverityMedium,
			want: listing{
				Report:   path,
				Severity: SeverityMedium,
				Mark:     AllMarks,
				Comments: []comment{
					{Mark: "open", Severity: "high", Category: "bug", Path: "src/a.go", Lines: "L10-L12", MarkID: openID, Body: "Guard the <nil> case & retry."},
					{Mark: "fixed", Severity: "medium", Category: "bug", Path: "src/a.go", Lines: "L20", MarkID: fixedID},
				},
				Summary: summary{Open: 1, OpenMediumOrHigher: 1, Fixed: 1},
			},
		},
		{
			name: "high",
			min:  SeverityHigh,
			want: listing{
				Report:   path,
				Severity: SeverityHigh,
				Mark:     AllMarks,
				Comments: []comment{
					{Mark: "open", Severity: "high", Category: "bug", Path: "src/a.go", Lines: "L10-L12", MarkID: openID, Body: "Guard the <nil> case & retry."},
				},
				Summary: summary{Open: 1, OpenMediumOrHigher: 1},
			},
		},
	}

	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			var out bytes.Buffer
			require.NoError(t, List(&out, path, tc.min, AllMarks))

			var got listing
			require.NoError(t, json.Unmarshal(out.Bytes(), &got), out.String())
			require.Equal(t, tc.want, got)
		})
	}
}

func TestListWritesAnEmptyCommentsArray(t *testing.T) {
	var out bytes.Buffer

	require.NoError(t, List(&out, writeReport(t, `<span class="file-path">src/a.go</span>`), SeverityLow, OpenMark))

	require.Contains(t, out.String(), `"comments": []`)
}

func TestListErrorsOnMissingReport(t *testing.T) {
	err := List(&bytes.Buffer{}, filepath.Join(t.TempDir(), "missing.html"), SeverityLow, OpenMark)
	require.Error(t, err)
	require.Contains(t, err.Error(), "reading")
}

func TestGetWritesTheFullComment(t *testing.T) {
	var out bytes.Buffer
	path := fixture(t)

	require.NoError(t, Get(&out, path, openID))

	var got detail
	require.NoError(t, json.Unmarshal(out.Bytes(), &got), out.String())
	require.Equal(t, detail{
		Report:       path,
		MarkID:       openID,
		Mark:         "open",
		Severity:     "high",
		Category:     "bug",
		Path:         "src/a.go",
		Lines:        "L10-L12",
		Body:         "Guard the <nil> case & retry.",
		ExistingCode: "\tif err != nil {\n\t\treturn err",
		Suggestion:   "\tif err != nil && x {\n\t\treturn err\n\t}",
	}, got)
}

func TestGetLeavesPanelsEmptyWhenAbsent(t *testing.T) {
	var out bytes.Buffer
	path := fixture(t)

	require.NoError(t, Get(&out, path, fixedID))

	var got detail
	require.NoError(t, json.Unmarshal(out.Bytes(), &got), out.String())
	require.Equal(t, "fixed", got.Mark)
	require.Equal(t, "Already fixed.", got.Body)
	require.Empty(t, got.ExistingCode)
	require.Empty(t, got.Suggestion)
}

func TestGetDoesNotTruncateLongBodies(t *testing.T) {
	body := strings.Repeat("a", 350)
	path := writeReport(t, `<span class="file-path">src/a.go</span>
<div class="comment-card" data-comment-card data-severity="low" data-mark-id="long#0" hidden>
  <div class="comment-lines sr-only">L1</div>
  <div class="comment-content">`+body+`</div>
  <div class="comment-actions"></div>
</div>`)
	var out bytes.Buffer

	require.NoError(t, Get(&out, path, "long#0"))

	var got detail
	require.NoError(t, json.Unmarshal(out.Bytes(), &got), out.String())
	require.Equal(t, body, got.Body)
}

func TestGetRejectsUnknownMarkID(t *testing.T) {
	err := Get(&bytes.Buffer{}, fixture(t), "missing#0")
	require.ErrorContains(t, err, "found 0 cards for missing#0")
}

func TestGetRejectsDuplicateMarkID(t *testing.T) {
	cardText := `<div class="comment-card" data-comment-card data-severity="high" data-mark-id="dup#0" hidden>
  <span class="comment-badge mark-chip" data-mark-chip hidden></span>
  <div class="comment-actions"></div>
</div>`
	path := writeReport(t, cardText+cardText)

	err := Get(&bytes.Buffer{}, path, "dup#0")
	require.ErrorContains(t, err, "found 2 cards for dup#0")
}

func TestMarkFixedMarksTheCard(t *testing.T) {
	path := fixture(t)

	changed, err := MarkFixed(path, openID)
	require.NoError(t, err)
	require.True(t, changed)

	got := readFile(t, path)
	require.Contains(t, got, `data-mark-id="`+openID+`" hidden data-mark="fixed">`)
	require.Equal(t, 2, strings.Count(got, `data-mark="fixed"`))
	require.Contains(t, got, `data-mark="ignored"`)
}

func TestMarkFixedIsIdempotent(t *testing.T) {
	path := fixture(t)
	_, err := MarkFixed(path, openID)
	require.NoError(t, err)
	marked := readFile(t, path)

	changed, err := MarkFixed(path, openID)
	require.NoError(t, err)
	require.False(t, changed)
	require.Equal(t, marked, readFile(t, path))
}

func TestMarkFixedReplacesAnIgnoredMark(t *testing.T) {
	path := fixture(t)

	changed, err := MarkFixed(path, ignoredID)
	require.NoError(t, err)
	require.True(t, changed)

	got := readFile(t, path)
	require.Contains(t, got, `data-mark-id="`+ignoredID+`" data-mark="fixed"`)
	require.NotContains(t, got, "mark-ignored")
}

func TestMarkFixedRejectsUnknownMarkID(t *testing.T) {
	path := fixture(t)
	before := readFile(t, path)

	_, err := MarkFixed(path, "missing#0")
	require.ErrorContains(t, err, "found 0 cards for missing#0")

	require.Equal(t, before, readFile(t, path))
}

func TestMarkFixedRejectsDuplicateMarkID(t *testing.T) {
	cardText := `<div class="comment-card" data-comment-card data-severity="high" data-mark-id="dup#0" hidden>
  <span class="comment-badge mark-chip" data-mark-chip hidden></span>
  <div class="comment-actions"></div>
</div>`
	path := writeReport(t, cardText+cardText)

	_, err := MarkFixed(path, "dup#0")
	require.ErrorContains(t, err, "found 2 cards for dup#0")
}

func TestMarkFixedRejectsMissingChip(t *testing.T) {
	path := writeReport(t, `<div class="comment-card" data-comment-card data-mark-id="solo#0" hidden>
  <div class="comment-actions"></div>
</div>`)

	_, err := MarkFixed(path, "solo#0")
	require.ErrorContains(t, err, "found 0 mark chips in solo#0")
}

func TestMarkFixedPreservesLineEndings(t *testing.T) {
	content := strings.ReplaceAll(readFile(t, fixture(t)), "\n", "\r\n")
	path := writeReport(t, content)

	changed, err := MarkFixed(path, openID)
	require.NoError(t, err)
	require.True(t, changed)

	got := readFile(t, path)
	require.Equal(t, strings.Count(got, "\r\n"), strings.Count(got, "\n"))
}
