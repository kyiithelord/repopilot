# API and internal protocol contract (draft v1)

All public routes live under `/api/v1`. JSON errors use `{ "error": { "code": "...", "message": "...", "request_id": "..." } }`. List routes accept `limit` (1–100, default 25) and opaque `cursor`. Every resource lookup is scoped to an authenticated workspace in shared deployments. The initial local deployment binds to localhost and is single-user.

| Method | Route | Purpose |
| --- | --- | --- |
| GET | `/health/live`, `/health/ready` | Process and dependency readiness |
| POST | `/repositories` | Import approved URL or local CLI handoff; returns repository ID |
| GET/DELETE | `/repositories/{id}` | Metadata and safe deletion |
| POST | `/repositories/{id}/analyses` | Start idempotent analysis for snapshot |
| GET | `/analyses/{id}` | Status, progress, errors, snapshot and version |
| GET | `/analyses/{id}/events` | SSE progress; reconnect with last event ID |
| POST | `/analyses/{id}/cancel` | Request cancellation |
| GET | `/analyses/{id}/files` | Paginated file metadata |
| GET | `/analyses/{id}/files/{path}` | Bounded source preview |
| GET | `/analyses/{id}/symbols`, `/search` | Filtered, paginated findings |
| GET | `/analyses/{id}/graph/nodes`, `/graph/edges` | Bounded graph query |
| GET | `/analyses/{id}/graph/neighborhood` | Depth and node-count bounded traversal |
| GET | `/analyses/{id}/api-endpoints`, `/database-entities` | Evidence-backed adapters |
| GET | `/analyses/{id}/onboarding` | Deterministic Markdown |
| POST | `/analyses/{id}/conversations` | Optional provider-backed chat |

The Go-to-Python protocol is private, versioned as `analyzer.v1`. A job request contains `analysis_id`, `repository_id`, `snapshot_id`, read-only source location, resource limits and requested adapters. The result contains graph schema version, file inventory, findings and skipped-file reasons. API code validates all returned paths and versions before persistence. No arbitrary source path from the browser is passed to the worker.

The schema at `packages/graph-schema/schema.json` is the canonical graph shape. This contract is a planning deliverable; endpoint implementation status is in `IMPLEMENTATION_STATUS.md`.

## Implemented local subset

`POST /api/v1/analyses` accepts `{ "path": "relative/path" }` or `{ "path": "https://github.com/owner/repo" }`. It analyzes synchronously and returns ID, snapshot, Git commit when relevant, file count and node count. `GET /api/v1/analyses/{id}`, `/graph`, `/files`, `/files/{path}`, `/onboarding`, and `DELETE /api/v1/analyses/{id}` are implemented. Analysis state is in memory; there are no jobs, pagination, authentication or persistent data yet. Only local binding is supported.
