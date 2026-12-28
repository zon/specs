---
name: write-project
description: Creates and validates project files listing the requirements a coding agent works through, one per iteration, plus runbooks for steps between projects. Use when the user wants to plan work for the agent or create or update a project file.
---

# Write Project

Create a well-formed project file based on the user's description of the work to be done.

## Steps

1. **Understand the work.** If the user's request is vague, ask clarifying questions:
   - What change does this project cover?
   - Does the work need multiple projects or a runbook between them?
   - Does the work require a version bump?

2. **Read the format docs** to refresh your understanding:
   - [docs/zpecs/project.md](docs/zpecs/project.md)
   - [docs/zpecs/project-requirements.md](docs/zpecs/project-requirements.md)
   - [docs/zpecs/project-runbook.md](docs/zpecs/project-runbook.md)

3. **Plan for the agent.** Size each project to what the agent can do in one iteration. Plan multiple projects when the agent needs help, and write a runbook with its own step index and slug when the agent needs something between them.

4. **Draft the requirements.** Write one entry per iteration, stating the outcome rather than the implementation, and split anything that needs more than one round of work into separate entries. Cover the edge cases and operational requirements the user's description implies, and add the version bump if one is needed.

5. **Write the files.** For a single project, write `./projects/<slug>.yaml`. For incremental projects, write each project at `./projects/<slug>/<step-index>-<step-slug>.yaml` and any runbook at `./projects/<slug>/<step-index>-<step-slug>-runbook.md`. Each project file is a top-level list of strings, following the format in [docs/zpecs/project.md](docs/zpecs/project.md).

6. **Validate.** Confirm each project file parses as a list holding at least one non-empty entry. Empty entries, such as null, `false`, `0`, and blank strings, are typically dropped during resolution, so never leave a placeholder in the list. If the project's runner provides a validation command, use it.

7. **Report** the file paths and a one-line summary of what each project covers.
