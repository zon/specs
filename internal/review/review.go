// Package review reads and marks comments in an open-code-review report.
package review

import (
	"encoding/json"
	"fmt"
	"html"
	"io"
	"os"
	"regexp"
	"strings"
)

// DefaultReport is the report the commands read when the user names none.
const DefaultReport = "review.html"

// Severity is the lowest comment severity the list prints.
type Severity string

const (
	// SeverityLow is the lowest severity.
	SeverityLow Severity = "low"
	// SeverityMedium is above low.
	SeverityMedium Severity = "medium"
	// SeverityHigh is above medium.
	SeverityHigh Severity = "high"
	// SeverityCritical is the highest severity.
	SeverityCritical Severity = "critical"
)

// rank orders severities from low to critical. A missing severity counts as
// low, so a run without a filter lists every comment.
func (s Severity) rank() int {
	switch s {
	case SeverityCritical:
		return 4
	case SeverityHigh:
		return 3
	case SeverityMedium:
		return 2
	default:
		return 1
	}
}

// Mark selects which mark states the list prints.
type Mark string

const (
	// OpenMark prints unmarked comments.
	OpenMark Mark = "open"
	// FixedMark prints comments marked fixed.
	FixedMark Mark = "fixed"
	// IgnoredMark prints comments marked ignored.
	IgnoredMark Mark = "ignored"
	// AllMarks prints comments in every state.
	AllMarks Mark = "all"
)

// allows reports whether a comment in state passes the filter.
func (m Mark) allows(state string) bool {
	return m == AllMarks || string(m) == state
}

// fixedChip replaces a card's hidden chip when the card is marked fixed.
const fixedChip = `<span class="comment-badge mark-chip mark-fixed" data-mark-chip>fixed</span>`

var (
	// card matches a file header or a comment card up to its actions.
	cardRE = regexp.MustCompile(`(?s)<span class="file-path">(.*?)</span>|<div class="comment-card"([^>]*)>(.*?)<div class="comment-actions">`)
	// cardTag matches a comment card's opening tag.
	cardTagRE = regexp.MustCompile(`<div class="comment-card"([^>]*)>`)
	// filePath matches a comment file header.
	filePathRE = regexp.MustCompile(`<span class="file-path">(.*?)</span>`)
	// attribute matches one attribute and its value.
	attributeRE = regexp.MustCompile(`([a-z-]+)="([^"]*)"`)
	// lines matches a comment's line range.
	linesRE = regexp.MustCompile(`<span class="comment-lines sr-only">([^<]*)</span>`)
	// content matches a comment's body.
	contentRE = regexp.MustCompile(`(?s)<div class="comment-content">(.*?)</div>`)
	// existing matches the existing-code panel.
	existingRE = regexp.MustCompile(`(?s)<div class="code-panel code-existing">.*?<pre[^>]*>(.*?)</pre>`)
	// suggestion matches the suggested-change panel.
	suggestionRE = regexp.MustCompile(`(?s)<div class="code-panel code-suggestion">.*?<pre[^>]*><code>(.*?)</code></pre>`)
	// lineText matches one line in the existing-code panel.
	lineTextRE = regexp.MustCompile(`(?s)<span class="line-text">(.*?)</span>`)
	// lineNo matches a line number in the existing-code panel.
	lineNoRE = regexp.MustCompile(`(?s)<span class="line-no"[^>]*>.*?</span>`)
	// tag matches any markup.
	tagRE = regexp.MustCompile(`<[^>]+>`)
	// mark matches a fixed or ignored mark attribute.
	markRE = regexp.MustCompile(`data-mark="[^"]*"`)
	// chip matches a comment's mark chip.
	chipRE = regexp.MustCompile(`(?s)<span class="comment-badge mark-chip[^"]*" data-mark-chip[^>]*>.*?</span>`)
)

// comment is one listed review comment.
type comment struct {
	Mark     string `json:"mark"`
	Severity string `json:"severity"`
	Category string `json:"category"`
	Path     string `json:"path"`
	Lines    string `json:"lines"`
	MarkID   string `json:"mark_id"`
	Body     string `json:"body"`
}

// summary counts the listed comments.
type summary struct {
	Open               int `json:"open"`
	OpenMediumOrHigher int `json:"open_medium_or_higher"`
	Fixed              int `json:"fixed"`
	Ignored            int `json:"ignored"`
}

// listing is the JSON document List writes.
type listing struct {
	Report   string    `json:"report"`
	Severity Severity  `json:"severity"`
	Mark     Mark      `json:"mark"`
	Comments []comment `json:"comments"`
	Summary  summary   `json:"summary"`
}

// detail is the JSON document Get writes.
type detail struct {
	Report       string `json:"report"`
	MarkID       string `json:"mark_id"`
	Mark         string `json:"mark"`
	Severity     string `json:"severity"`
	Category     string `json:"category"`
	Path         string `json:"path"`
	Lines        string `json:"lines"`
	Body         string `json:"body"`
	ExistingCode string `json:"existing_code"`
	Suggestion   string `json:"suggestion"`
}

// List writes the comments at or above min severity in the selected mark
// states as a JSON document of comments and counts. A comment's body is an
// excerpt of at most 300 characters.
func List(w io.Writer, path string, min Severity, marks Mark) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	s := string(data)
	doc := listing{Report: path, Severity: min, Mark: marks, Comments: []comment{}}
	source := ""
	for _, m := range cardRE.FindAllStringSubmatch(s, -1) {
		if m[1] != "" {
			source = html.UnescapeString(m[1])
			continue
		}
		attrs := attributes(m[2])
		if Severity(attrs["data-severity"]).rank() < min.rank() {
			continue
		}
		state := markState(attrs)
		if !marks.allows(state) {
			continue
		}
		body := ""
		if state == "open" {
			body = excerpt(m[3])
		}
		doc.Comments = append(doc.Comments, comment{
			Mark:     state,
			Severity: attrs["data-severity"],
			Category: attrs["data-category"],
			Path:     source,
			Lines:    lineRange(m[3]),
			MarkID:   attrs["data-mark-id"],
			Body:     body,
		})
		doc.Summary.add(state, attrs["data-severity"])
	}
	return writeJSON(w, doc)
}

// Summary add counts one listed comment.
func (s *summary) add(state, severity string) {
	switch state {
	case "open":
		s.Open++
	case "fixed":
		s.Fixed++
	case "ignored":
		s.Ignored++
	}
	if state == "open" {
		switch severity {
		case "critical", "high", "medium":
			s.OpenMediumOrHigher++
		}
	}
}

// Get writes the comment with markID as a JSON detail document. Its body
// is the full comment text, followed by the existing code and suggested
// change when the report has them.
func Get(w io.Writer, path, markID string) error {
	data, err := os.ReadFile(path)
	if err != nil {
		return fmt.Errorf("reading %s: %w", path, err)
	}
	s := string(data)
	m, err := findCard(s, markID)
	if err != nil {
		return err
	}
	doc := detail{
		Report:       path,
		MarkID:       markID,
		Mark:         markState(m.attrs),
		Severity:     m.attrs["data-severity"],
		Category:     m.attrs["data-category"],
		Path:         sourcePath(s, m.start),
		Lines:        lineRange(m.html),
		Body:         bodyText(m.html),
		ExistingCode: existingCode(m.html),
		Suggestion:   suggestionCode(m.html),
	}
	return writeJSON(w, doc)
}

// MarkFixed sets the comment with markID to fixed and replaces its hidden
// chip with the fixed chip. It reports whether it changed the file.
func MarkFixed(path, markID string) (bool, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return false, fmt.Errorf("reading %s: %w", path, err)
	}
	s := string(data)
	m, err := findCard(s, markID)
	if err != nil {
		return false, err
	}
	newTag := m.tag
	if markRE.MatchString(m.tag) {
		newTag = markRE.ReplaceAllString(m.tag, `data-mark="fixed"`)
	} else {
		newTag = m.tag[:len(m.tag)-1] + ` data-mark="fixed">`
	}
	chips := chipRE.FindAllString(m.html, -1)
	if len(chips) != 1 {
		return false, fmt.Errorf("found %d mark chips in %s, expected 1", len(chips), markID)
	}
	fixed := strings.Replace(m.html, m.tag, newTag, 1)
	fixed = chipRE.ReplaceAllString(fixed, fixedChip)
	if fixed == m.html {
		return false, nil
	}
	if err := os.WriteFile(path, []byte(s[:m.start]+fixed+s[m.end:]), 0o644); err != nil {
		return false, fmt.Errorf("writing %s: %w", path, err)
	}
	return true, nil
}

// cardMatch is one comment card and its position in the report.
type cardMatch struct {
	start int
	end   int
	tag   string
	html  string
	attrs map[string]string
}

// findCard returns the card whose data-mark-id matches markID.
func findCard(s, markID string) (cardMatch, error) {
	tags := cardTagRE.FindAllStringSubmatchIndex(s, -1)
	var hits [][]int
	for _, m := range tags {
		if strings.Contains(s[m[2]:m[3]], `data-mark-id="`+markID+`"`) {
			hits = append(hits, m)
		}
	}
	if len(hits) != 1 {
		return cardMatch{}, fmt.Errorf("found %d cards for %s, expected 1", len(hits), markID)
	}
	hit := hits[0]
	end := len(s)
	for _, m := range tags {
		if m[0] > hit[0] {
			end = m[0]
			break
		}
	}
	return cardMatch{
		start: hit[0],
		end:   end,
		tag:   s[hit[0]:hit[1]],
		html:  s[hit[0]:end],
		attrs: attributes(s[hit[2]:hit[3]]),
	}, nil
}

// markState returns the card's mark state, defaulting to open.
func markState(attrs map[string]string) string {
	if state := attrs["data-mark"]; state != "" {
		return state
	}
	return "open"
}

// lineRange returns the card's reported line range.
func lineRange(card string) string {
	hit := linesRE.FindStringSubmatch(card)
	if hit == nil {
		return ""
	}
	return hit[1]
}

// sourcePath returns the last file header before pos.
func sourcePath(s string, pos int) string {
	hits := filePathRE.FindAllStringSubmatch(s[:pos], -1)
	if len(hits) == 0 {
		return ""
	}
	return html.UnescapeString(hits[len(hits)-1][1])
}

// bodyText returns the card's full comment text without markup.
func bodyText(card string) string {
	hit := contentRE.FindStringSubmatch(card)
	if hit == nil {
		return ""
	}
	return strings.TrimSpace(html.UnescapeString(tagRE.ReplaceAllString(hit[1], "")))
}

// excerpt returns the comment text on one line, cut to 300 characters.
func excerpt(card string) string {
	text := strings.ReplaceAll(bodyText(card), "\n", " ")
	runes := []rune(text)
	if len(runes) > 300 {
		runes = runes[:300]
	}
	return string(runes)
}

// existingCode returns the existing-code panel's lines.
func existingCode(card string) string {
	hit := existingRE.FindStringSubmatch(card)
	if hit == nil {
		return ""
	}
	lines := lineTextRE.FindAllStringSubmatch(hit[1], -1)
	if len(lines) == 0 {
		return strings.TrimSpace(html.UnescapeString(tagRE.ReplaceAllString(lineNoRE.ReplaceAllString(hit[1], ""), "")))
	}
	text := make([]string, len(lines))
	for i, line := range lines {
		text[i] = html.UnescapeString(line[1])
	}
	return strings.Join(text, "\n")
}

// suggestionCode returns the suggested-change panel's text.
func suggestionCode(card string) string {
	hit := suggestionRE.FindStringSubmatch(card)
	if hit == nil {
		return ""
	}
	return html.UnescapeString(tagRE.ReplaceAllString(hit[1], ""))
}

// attributes returns the attributes in an opening tag, keyed by name.
func attributes(tagText string) map[string]string {
	attrs := map[string]string{}
	for _, hit := range attributeRE.FindAllStringSubmatch(tagText, -1) {
		attrs[hit[1]] = hit[2]
	}
	return attrs
}

// writeJSON writes v as indented JSON without HTML escaping.
func writeJSON(w io.Writer, v any) error {
	enc := json.NewEncoder(w)
	enc.SetEscapeHTML(false)
	enc.SetIndent("", "  ")
	if err := enc.Encode(v); err != nil {
		return fmt.Errorf("writing json: %w", err)
	}
	return nil
}
