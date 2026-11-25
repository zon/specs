# CLI Review Specification

## Purpose
Read the comments in an open-code-review report, list their mark state, show one in full, and mark one fixed.

## Requirements

### Requirement: Report Path
The system SHALL read the report named by the command's last positional argument. When the user omits it, the report is `review.html`.

#### Scenario: Default report
- GIVEN `zpecs review list`
- WHEN the command runs
- THEN it reads `review.html`

#### Scenario: Named report
- GIVEN `zpecs review fix <mark-id> reports/other.html`
- WHEN the command runs
- THEN it reads `reports/other.html`

#### Scenario: Missing report
- GIVEN a report path that does not exist
- WHEN the command runs
- THEN it errors

### Requirement: List Comments
The system SHALL write a JSON document with the report path, the severity filter, the mark filter, a `comments` array, and a `summary` object. Each comment SHALL have `mark`, `severity`, `category`, `path`, `lines`, `mark_id`, and `body`. The mark SHALL be `fixed`, `ignored`, or `open`. `body` SHALL be an excerpt of at most 300 characters for open comments and empty for marked comments. The summary SHALL count the listed comments by mark and count the listed open comments at medium severity or higher.

#### Scenario: Comment fields
- GIVEN a report with an open comment
- WHEN `zpecs review list` runs
- THEN the comment appears in `comments` with its mark, severity, category, path, line range, mark id, and body

#### Scenario: Marked comment body
- GIVEN a fixed or ignored comment
- WHEN `zpecs review list` runs
- THEN its `body` is empty

#### Scenario: Summary
- WHEN `zpecs review list` runs
- THEN `summary.open`, `summary.fixed`, and `summary.ignored` count the listed comments
- AND `summary.open_medium_or_higher` counts the listed open comments at medium severity or higher

#### Scenario: No comments
- GIVEN no comment passes the severity filter
- WHEN `zpecs review list` runs
- THEN `comments` is an empty array

### Requirement: Severity Filter
The system SHALL accept `--severity critical`, `high`, `medium`, or `low` for `review list` and print only comments at that severity or higher. The default SHALL be `low`.

#### Scenario: Filtered list
- GIVEN `zpecs review list --severity high`
- AND comments at high and low severity
- WHEN the command runs
- THEN only the high comment is listed
- AND the document's `severity` is `high`

#### Scenario: Invalid severity
- GIVEN `--severity urgent`
- WHEN the command runs
- THEN it errors and lists nothing

### Requirement: Mark Filter
The system SHALL list only open comments by default. It SHALL accept `--mark open`, `fixed`, `ignored`, or `all` for `review list`.

#### Scenario: Open comments by default
- GIVEN a report with open, fixed, and ignored comments
- WHEN `zpecs review list` runs without `--mark`
- THEN only open comments are listed

#### Scenario: Other mark state
- GIVEN `zpecs review list --mark fixed`
- WHEN the command runs
- THEN only fixed comments are listed

#### Scenario: Every mark state
- GIVEN `zpecs review list --mark all`
- WHEN the command runs
- THEN open, fixed, and ignored comments are listed

#### Scenario: Invalid mark
- GIVEN `--mark stale`
- WHEN the command runs
- THEN it errors and lists nothing

### Requirement: Get Comment
The system SHALL accept a mark id for `review get` and write that comment as a JSON document with `report`, `mark_id`, `mark`, `severity`, `category`, `path`, `lines`, `body`, `existing_code`, and `suggestion`. The body SHALL be the full comment text. A code panel the report lacks SHALL be an empty string.

#### Scenario: Comment detail
- GIVEN `zpecs review get <mark-id>`
- WHEN the command runs
- THEN the document names the report, mark id, mark, severity, category, path, and line range
- AND the body is the full comment text
- AND the existing code and suggestion hold the report's panels

#### Scenario: Missing panels
- GIVEN a comment without a suggested change
- WHEN `zpecs review get` runs
- THEN `suggestion` is empty

#### Scenario: Unknown mark id
- GIVEN a mark id that matches no comment
- WHEN `zpecs review get` runs
- THEN it errors

#### Scenario: Duplicate mark id
- GIVEN a mark id that matches more than one comment
- WHEN `zpecs review get` runs
- THEN it errors

### Requirement: Mark Fixed
The system SHALL set `data-mark="fixed"` on the comment whose `data-mark-id` matches the given id and replace that comment's mark chip with the fixed chip. It SHALL leave the rest of the report unchanged.

#### Scenario: Mark an open comment
- GIVEN `zpecs review fix <mark-id>`
- AND an open comment with that mark id
- WHEN the command runs
- THEN the comment carries `data-mark="fixed"`
- AND its chip reads `fixed`

#### Scenario: Replace another mark
- GIVEN a comment marked `ignored`
- WHEN `zpecs review fix` runs with its mark id
- THEN the comment carries `data-mark="fixed"`

#### Scenario: Already fixed
- GIVEN a comment already marked `fixed`
- WHEN `zpecs review fix` runs with its mark id
- THEN the report is unchanged
- AND the command reports that the comment was already fixed

#### Scenario: Unknown mark id
- GIVEN a mark id that matches no comment
- WHEN `zpecs review fix` runs
- THEN it errors and leaves the report unchanged

#### Scenario: Duplicate mark id
- GIVEN a mark id that matches more than one comment
- WHEN `zpecs review fix` runs
- THEN it errors and leaves the report unchanged
