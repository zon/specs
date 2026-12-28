# Glossary

Terms used throughout these documents.

## App

A runnable the project ships, like a server, worker, or CLI. Apps can group [specs](specs.md) by the runtime that serves them.

## Component

A collection of resources in the repo that build the project.{{if .orchestration}} See [Architecture Format](architecture-outline.md).{{end}}

## Feature

A coherent slice of user-facing or system-facing behavior: something a user can do, or something the system does for them.

## Scenario

A concrete example of a requirement in action, in Given/When/Then form. Scenarios live in a [spec](specs.md).

## Project

A YAML or JSON file listing [project requirements](glossary.md#project-requirement) for a coding agent. See [Project Format](project.md).

## Project Requirement

A unit of work for one iteration of a coding agent, listed in a [project](project.md). See [Writing Requirements](project-requirements.md).

## Project Runbook

A Markdown file with concise steps for what an agent needs between projects. See [Writing Runbooks](project-runbook.md).

## Deep Module

A module with a simple interface over a complex implementation.

## Pure Module

A module that contains only value objects and pure functions: no I/O, no shared state, no external calls.

## Implementation Module

A module that does the low-level work: database queries, API calls, file I/O, data transformations.{{if .orchestration}} See [Architecture Guidelines](architecture.md).

## Orchestration Module

A module that coordinates other modules. See [Orchestration Pattern](orchestration.md).{{end}}
