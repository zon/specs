# CLI

The `zpecs` CLI renders this repository's definitions into a project's `.claude` or `.opencode` directory. It syncs the standards docs into the project's `docs/zpecs/`.

It is a Go program that parses arguments with [kong](https://github.com/alecthomas/kong).

## Commands

`update` takes an optional scope:

- `update` — render skill definitions, and sync the standards docs
- `update skills` — render skill definitions only
- `update agents` — render agent definitions only
- `update docs` — sync the standards docs only

All four take the same flags. A full `update` skips agents unless you pass `--agents`. Docs always go to `docs/zpecs/`, so `--target` only picks where skills and agents go:

| Flag | Meaning |
|---|---|
| `--agents` | Also render agents in a full update. Off by default |
| `--orchestration` | Also render orchestration-only content, including the architecture docs. Off by default, on once a docs run records it |
| `--process` | Also render process-only content. Off by default, on once a docs run records it |
| `--design` | Also render design-only content. Off by default, on once a docs run records it |
| `--target` | Render for `opencode` (default) or `claude` |
| `--source` | Path to a local directory, or a repository URL to clone. Omit it to read from GitHub |
| `--branch` | Branch to read from a remote source. Defaults to `main` |
| `--version` | Print the version and quit |

`ZPECS_SOURCE` sets the source when `--source` is absent.

## Review

`review` works with an open-code-review session report:

- `review list [REPORT]` — print the comments and their counts as JSON
- `review get MARK_ID [REPORT]` — print one comment in full as JSON
- `review fix MARK_ID [REPORT]` — mark the comment with that `data-mark-id` as fixed

`REPORT` defaults to `review.html` at the repository root. `review list` lists only open comments by default and writes a JSON document with a `comments` array and a `summary` object. Each comment has `mark`, `severity`, `category`, `path`, `lines`, `mark_id`, and `body`. `body` is a 300-character excerpt for open comments and empty for marked comments. `summary` counts the listed comments by mark and counts listed open comments at medium severity or higher. `review fix` changes only the matching card and reports when it was already fixed.

`review list` takes `--severity critical|high|medium|low` to print only comments at that severity or higher. It defaults to `low`, which prints every severity.

`review list` takes `--mark open|fixed|ignored|all` to choose which mark states to print. It defaults to `open`. Pass `--mark all` to see fixed and ignored comments too.

`review get` writes one comment as JSON with `report`, `mark_id`, `mark`, `severity`, `category`, `path`, `lines`, the full `body`, `existing_code`, and `suggestion`. A panel the report lacks is an empty string.

## Definitions

Definitions are the neutral source of truth. They live in the GitHub repository:

```
skills/<name>/SKILL.md
skills/<name>/<path>
agents/<name>.md
docs/zpecs/<name>.md
```

Skills follow the [Agent Skills spec](https://agentskills.io/specification). A skill's support files, such as scripts and references, are copied verbatim beside its `SKILL.md`. Agents follow the [Agent Format](agent-format.md). Docs are copied verbatim.

## Source

A local source must have the same layout as the repository.

## Target

The commands must run inside a git repository, locate the repo root, and write there:

- `claude` — `.claude/skills/<name>/` and `.claude/agents/<name>.md`
- `opencode` — `.opencode/skills/<name>/` and `.opencode/agents/<name>.md`
- `docs` — `docs/zpecs/<name>.md`. Docs are target-independent

A skill's directory holds its `SKILL.md` and every support file.

The `.zpecs` manifest records which files the run wrote. The docs manifest also records the feature flags the run enabled. It uses the same owned-file semantics as the other targets: it replaces the files it wrote before and leaves everything else alone. The manifest is removed when it would be empty, so a repo whose `docs/zpecs/` files came from a copy never accumulates one.

A feature the docs run enables stays on. A later run that passes no flag still selects that feature's content, so you pass `--orchestration` once. The recorded feature reaches every kind, so a later skills run gets it too.

The run creates missing directories. Stale definitions stop appearing.

## Rendering

Both targets read the same frontmatter fields but map them differently:

- claude agents use `name` and drop `mode`
- opencode agents use `mode` and drop `name`, defaulting to `subagent` when the definition omits it
- the `tools` list maps to `tools` in claude agents. In opencode agents it maps to deny rules for every tool not in the list
