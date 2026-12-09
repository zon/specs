## Zpecs

* [Milestones](docs/milestones.md) - High level objectives
* [Regressions](regressions.md) - How to organize and resolve bugs and problems found during other work
* [Code](docs/zpecs/code.md) - Read before writing code
{{if .orchestration}}  * [Architecture](docs/zpecs/architecture.md) - Read before planning code structure
{{end}}  * [Dependencies](docs/zpecs/dependencies.md) - Read before adding, changing, or updating code dependencies
  * [Containers](docs/zpecs/containers.md) - Read before building or delivering a container image
* [Prose](docs/zpecs/prose.md) - Read before writing any kind of prose
* [Prompts](docs/zpecs/prompts.md) - Read before writing an agent prompt
* [Spec](docs/zpecs/specs.md) - Read before writing a spec
* [Project](docs/zpecs/project.md) - Read before writing a project
* [Glossary](docs/zpecs/glossary.md) - Read when a term is unclear
{{if .process}}* [Process](docs/zpecs/process.md) - Read before planning milestones, projects, or regressions
{{end}}{{if .design}}* [Design](docs/zpecs/design.md) - Read before writing a high level design doc
{{end}}{{if .orchestration}}* [Orchestration](docs/zpecs/orchestration.md) - Read before separating coordination logic from implementation
{{end}}
