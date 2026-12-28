# Implementation status

Updated: 2026-12-28

**Direction update:** The next product milestone is an Odoo button → model method → state mutation trace. The generic analyzer and graph below are existing foundation. The Odoo trace is not implemented yet. RepoPilot is a working name pending a distinct public name.

| Area | State | Evidence / next step |
| --- | --- | --- |
| Planning | Complete for first slice | Requirements, architecture, graph schema, API draft, threat model and checklist documented. |
| Local static analysis | Implemented with limits | Tree-sitter declarations/imports for Python, JS, TS/TSX and Go; literal local imports resolve when unambiguous; 6 Python tests pass. |
| Public GitHub import | CLI verified; API implemented | Host allowlist, no redirects/hooks/submodules; CLI analyzed `pallets/itsdangerous` at a recorded commit. Container remote import still needs network smoke test. |
| Go API and CLI | Initial local implementation | Analysis, graph, file preview, onboarding and deletion endpoints; path/origin tests pass. Results are in memory. |
| Browser | Initial implementation | React Flow graph, file list, source preview and onboarding; TypeScript/Vite build passes. No progressive server graph query yet. |
| Docker | Image built with host build network; container smoke tested | Local API create/graph/source/delete passed inside container. Default Compose build failed in this environment because Docker build containers could not resolve DNS. Host published port did not return a response here; container health check succeeded. |
| Persistence, jobs, queue, AI and framework adapters | Planned | PostgreSQL, Redis, SSE, API/database extraction and Ollama remain to implement. |

No release or performance claim has been made. This build is local-only and not ready for shared deployment.
