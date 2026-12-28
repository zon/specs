# Project Format

A project is a YAML or JSON file holding a list of requirements. Each entry is one unit of work: one iteration of a coding agent.

## Planning for Agents

Plan projects with the agent's capabilities in mind. Size each requirement so the agent can make the change and verify it in one iteration.

Plan multiple projects when the agent needs additional help. End each project in a state the agent can understand and check.

When the agent needs help between projects, write a runbook. See [Writing Runbooks](project-runbook.md).

## File Location

Project files live under `/projects/` at the repo root.

A single project uses its slug as the file name:

```
/projects/<slug>.yaml
```

Incremental projects use a directory named after the plan slug. Put each project in the directory, with a step index to order it:

```
/projects/<slug>/<step-index>-<step-slug>.yaml
```

Use a zero-padded step index, like `01`, so the files sort in order. The file name is the project slug, which a runner conventionally uses as the branch name.

## Runbooks

Runbooks use their own step index and slug:

```
/projects/<slug>/<step-index>-<step-slug>-runbook.md
```

## Shape

```yaml
- Reports can be exported as CSV from GET /reports/:id/export
- A request for a non-existent report ID returns 404
- A malformed report ID returns 400 with a descriptive error message
- Apply a semver minor bump to the app version
```

## Writing Requirements

The agent sees the selected requirement and the rest of the file, so write each entry to stand on its own. See [Writing Requirements](project-requirements.md).

## Version Bumps

If the repo uses versioning, add an entry for the bump. Name the level, not the target version. The agent finds the current version and applies the bump. Each versioned resource is bumped according to how its own interface changes:

- **patch** — bug fixes, refactoring, small internal changes
- **minor** — new features added in a backwards-compatible way
- **major** — breaking changes to the API, CLI, or behavior
