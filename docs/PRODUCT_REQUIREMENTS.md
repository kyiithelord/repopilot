# Product requirements (Milestone 0)

This is the original broad product plan. The current MVP scope is [PRODUCT_PIVOT.md](PRODUCT_PIVOT.md); use that document for new implementation decisions.

## Problem and audience

Developers joining an unfamiliar codebase need to locate entry points, dependencies, APIs, and data models without trusting generated descriptions. RepoPilot should make the path from a finding to its source file short and clear. Its first audience is a developer analyzing a repository on their own machine.

## MVP scope and order

1. Local directory analysis through a CLI, with bounded, read-only scanning.
2. Import a public GitHub repository at a selected immutable commit, with safe URL and storage handling.
3. Tree-sitter parsing for Python, JavaScript, TypeScript and Go; source-backed symbols and imports.
4. Persist snapshots and a versioned graph, with search and bounded traversal.
5. Browser source navigation and an interactive architecture graph.
6. Evidence-backed API and database extraction for supported patterns.
7. Deterministic onboarding document generation.
8. Optional Ollama answers with citations and an explicit insufficient-evidence response.
9. Deletion, progress, failures, tests, and self-hosted installation.

Git history analysis, cloud AI providers, broad framework coverage, multi-user collaboration, and IDE integrations are after the MVP. Unsupported extraction must be shown as absent or unknown, never invented.

## Measurable acceptance criteria

- A 4-language fixture produces a repeatable graph with repository, file, symbol and import records. Every record points to a relative path and line range.
- A local directory is analyzed without running any file in it, and a symlink leaving the root is ignored.
- Unknown/binary/oversized/sensitive files are skipped with a reason; file and total-byte limits stop resource exhaustion.
- Public GitHub import is restricted to approved hosts and immutable snapshots; failed imports have actionable errors.
- A user can select a graph node and navigate to its source; the graph is paginated or progressively loaded for large repositories.
- Documented framework fixtures yield only supported endpoints and schema entities, with uncertainty labels.
- Onboarding Markdown cites real files. AI can be disabled and no paid credentials are required.
- Tests, container startup, and the documented local workflow pass before any release claim.

## Product constraints

Local-first, self-hosted, no hidden telemetry, read-only treatment of imported code, opt-in cloud transmission, English source text with UI ready for localization, and accessible keyboard navigation. A development estimate is not a release commitment.
