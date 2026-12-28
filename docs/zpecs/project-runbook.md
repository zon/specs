# Writing Runbooks

A runbook describes what an agent needs between projects. Write one when the agent needs something it cannot do itself, such as access, credentials, or a deployment.

## Format

Put the runbook in the plan directory:

```
/projects/<slug>/<step-index>-<step-slug>-runbook.md
```

A runbook is its own step, so give it its own step index and slug. The index places it between the projects:

```
/projects/report-export/
├── 01-add-export-endpoint.yaml
├── 02-provision-staging-runbook.md
└── 03-add-export-ui.yaml
```

```markdown
# Provision staging database

1. Create a staging database.
2. Add `DATABASE_URL` to the repository secrets.
3. Run `psql "$DATABASE_URL" -f schema.sql` and confirm the command succeeds.
```

## Guidelines

- Include only steps the agent cannot do itself
- Write one action per step, in order
- Name the exact access, value, or state the next project needs
- Stop when the next project has what it needs
- Omit background and rationale
