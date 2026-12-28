# Specs

The document formats and standards for spec-driven development with AI coding agents. Everything in this directory installs into a project at `docs/zpecs/`. The paths are the same, so every link resolves identically.

## Formats

- [Spec](specs.md) — behavior contracts: structured requirements and scenarios
{{if .orchestration}}- [Architecture](architecture-outline.md) — the components of an application, in YAML
{{end}}- [Project](project.md) — a list of requirements for a coding agent to work through

## Standards

{{if .process}}- [Development Process](process.md) — the layered process from milestones to regressions
{{end}}{{if .design}}- [Design](design.md) — how to write objective and experience design docs
{{end}}{{if .orchestration}}- [Orchestration](orchestration.md) — separates coordination logic from implementation detail
- [Architecture](architecture.md) — component placement, and what belongs in each component type
{{end}}- [Writing Requirements](project-requirements.md) — what makes a good unit of work
- [Writing Runbooks](project-runbook.md) — concise steps for what an agent needs between projects
- [Agent Prompts](prompts.md) — how to structure a single-task prompt
- [Dependencies](dependencies.md) — when to use one instead of writing your own, and which to hold back
- [Containers](containers.md) — how to build and deliver container images
- [Prose Guidelines](prose.md) — how to write and organize prose
- [Glossary](glossary.md) — terms used throughout these documents
