# Agent Instructions

This repository holds the spec formats and standards that projects install, and the Go source of the zpecs CLI that installs them.

## Code

Read the [code guidelines](docs/zpecs/code.md) before writing code.

## Prose

Read the [prose guidelines](docs/zpecs/prose.md) before writing any kind of prose. This includes docs, code comments, git descriptions, and agent communication.

## Editing Docs

Documents live in [docs/zpecs/](docs/zpecs/README.md) and install to `docs/zpecs/` in the target repository. The path is identical in both places, so relative links work everywhere.

- **Link between documents with plain relative links.** From inside `docs/zpecs/`, that is a bare filename: `[Architecture Format](architecture-outline.md)`.
- **Never rewrite a link to an absolute URL.** Install is a file copy. A raw GitHub URL would pin the target to whatever this repo looked like at install time.
- **Paths belonging to the target project stay unlinked.** `specs/architecture.yaml`, `specs/<path>.md`, `projects/<slug>.yaml`, `projects/<slug>/<step-index>-<step-slug>.yaml`, and `projects/<slug>/<step-index>-<step-slug>-runbook.md` are resolved wherever a skill runs, so write them as code spans.

## Editing Skills

Author skills in the central `skills/<name>/SKILL.md` directory. Use the `write-skill` skill, or follow the same rules by hand:

- The frontmatter `name` must match the directory name.
- Put scripts and other support files in the skill directory and reference them with relative paths. `zpecs` copies them beside `SKILL.md`.
- Reference documents with markdown links at their installed path: `[docs/zpecs/architecture.md](docs/zpecs/architecture.md)`. Never a bare path, never a code span.
- Reference documentation rather than restating it. See the `write-skill` and `write-agent` skills.

## Before Committing

```bash
just check
go test ./...
```

`just check` verifies every relative markdown link in the docs and skills resolves. `go test ./...` builds the CLI and runs its tests. Run both after any change.

## Versioning

The `VERSION` file holds the CLI version. The `just build` and `just install` recipes pass it into the binary.

Bump `VERSION` after you change code. Use semantic versioning. See [Version Bumps](docs/zpecs/project.md) for the levels.

## Keeping It Neutral

These documents describe how to write specs, architecture, and projects, and how to apply the orchestration pattern to code. They do not describe how any particular tool consumes them. When a rule depends on runner behavior, state the rule and note that the runner decides, rather than documenting one runner's flags. Completion state in particular never belongs in a project file.

## Zpecs

* [Milestones](docs/milestones.md) - High level objectives
* [Regressions](regressions.md) - How to organize and resolve bugs and problems found during other work
* [Code](docs/zpecs/code.md) - Read before writing code
  * [Architecture](docs/zpecs/architecture.md) - Read before planning code structure
  * [Dependencies](docs/zpecs/dependencies.md) - Read before adding, changing, or updating code dependencies
  * [Containers](docs/zpecs/containers.md) - Read before building or delivering a container image
* [Prose](docs/zpecs/prose.md) - Read before writing any kind of prose
* [Prompts](docs/zpecs/prompts.md) - Read before writing an agent prompt
* [Spec](docs/zpecs/specs.md) - Read before writing a spec
* [Project](docs/zpecs/project.md) - Read before writing a project
* [Glossary](docs/zpecs/glossary.md) - Read when a term is unclear
