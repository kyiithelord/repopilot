# Threat model (Milestone 0)

## Assets and boundaries

Assets: imported source, private credentials, stored snapshots, graph and conversation data, host filesystem, CPU/disk/network capacity. Boundaries: browser to Go API, Go API to import storage and database, queue to Python worker, and optional AI provider. Repository files, manifests, comments and documentation are attacker-controlled data.

| Threat | Initial control | Verification gate |
| --- | --- | --- |
| SSRF from repository URL | Exact HTTPS host allowlist; reject credentials, ports, IPs, redirects and unsafe Git protocols | URL and redirect tests |
| Path traversal and symlink escape | Canonical root check, no symlink following, safe archive extraction | Traversal and symlink fixtures |
| Decompression/size exhaustion | Entry, file, total bytes, file count, CPU/time limits | Oversized archive and tree tests |
| Execution via hooks/build scripts | No checkout hooks, submodule recursion, package install or repo commands | Malicious fixture with executable scripts |
| Secret leakage | Default sensitive-file exclusions; redact logs and docs; cloud AI opt-in | Secret fixture and log check |
| Prompt injection | Treat retrieved text as quoted data; no tool authority; refuse unsupported claims | README/comment injection fixture |
| Cross-workspace access | Workspace-scoped queries and authorization checks | Cross-workspace API tests |
| Browser injection | Render source as text; strict CSP; no arbitrary HTML | XSS fixture |
| Queue/job abuse | Concurrency, cancellation, retries and retention limits | Load and cancellation tests |

The current local analyzer implements only part of these controls. A passing test suite does not establish deployment security. Shared or remote deployment is blocked until authorization and isolation controls are implemented and reviewed.
