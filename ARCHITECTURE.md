# Architecture and decisions

## System boundary

The planned browser talks only to a versioned Go API. The Go API owns repository identity, access, jobs and persistence. A private Python service owns deterministic parsing and extraction. PostgreSQL stores snapshots and graph data; Redis carries bounded jobs and progress. Ollama is optional. Imported source is untrusted data. Neither service executes project scripts.

```mermaid
flowchart LR
  UI[React web] --> API[Go API]
  CLI[Go CLI] --> API
  API --> PG[(PostgreSQL)]
  API --> R[(Redis)]
  R --> Worker[Python worker]
  Worker --> PG
  Worker -. optional .-> AI[Ollama]
```

The first implementation slice runs the Python analyzer directly from the CLI so parsing can be validated before the distributed components exist. This is a documented transitional boundary, not a second analysis implementation.

## ADR-001: deterministic analysis first

Tree-sitter syntax trees provide source-backed declarations and imports. Framework adapters may add findings, but must report extraction method, confidence, and resolution status. AI never creates verified graph facts. This keeps offline use useful and avoids hallucinated structure.

## ADR-002: immutable analysis snapshots

An analysis identifies a Git commit SHA or a content-derived local snapshot ID, plus analyzer and graph schema versions. Findings from different snapshots are never silently merged. Reanalysis creates a new snapshot or reuses an identical completed one.

## ADR-003: bounded untrusted input

Discovery rejects symlinks and paths outside the root, skips binary and sensitive files, and limits file count, per-file bytes and total bytes. Remote import accepts only explicitly allowed HTTPS GitHub URLs, disables Git hooks/submodules and redirects, and uses bounded storage. Shared deployment requires authentication before import.

## ADR-004: one graph contract

`packages/graph-schema/schema.json` is the language-independent contract. Nodes and edges carry evidence and uncertainty. Graph queries must be server-bounded; the browser must not load every node at once.

## ADR-005: staged service deployment

Go, Python, React, PostgreSQL and Redis are a reasonable long-term separation, but initially increase operational cost. Each milestone must produce a runnable vertical path. Optional AI and advanced workers must not gate core startup.
