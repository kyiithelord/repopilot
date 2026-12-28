# RepoPilot (working name)

**Understand any codebase in minutes, not days.**

RepoPilot is an open-source, local-first developer onboarding project. The current prototype analyzes a local directory or public GitHub repository, extracts source-backed symbols and imports, and lets you explore a graph and source files. The focused product direction is an **action-to-business-logic trace**, starting with Odoo buttons and state changes. See [docs/PRODUCT_PIVOT.md](docs/PRODUCT_PIVOT.md).

## Current status

This repository is under active construction. See [IMPLEMENTATION_STATUS.md](IMPLEMENTATION_STATUS.md) for verified capabilities and [ROADMAP.md](ROADMAP.md) for deferred work. Do not use it as a shared or internet-facing service yet.

## Quick start

```sh
cd repopilot
docker compose up -d --build
```

Run this from an existing checkout. Open `http://localhost:3000`. Paste a public `https://github.com/owner/repository` URL, or a path relative to the mounted source root (for example `examples/four-languages`). Set `REPOPILOT_SOURCE_DIR` in `.env` to change the local source root. The app binds to localhost and mounts the source directory read-only. Analysis results currently live in memory and disappear on restart. Public import needs outbound HTTPS access from the container.

## Local analysis

Requires Python 3.12+ and the dependencies in `services/analyzer/requirements.txt`.

```sh
python3 -m venv .venv
.venv/bin/pip install -r services/analyzer/requirements.txt
PYTHONPATH=services/analyzer .venv/bin/python -m repopilot analyze . --output analysis.json
REPOPILOT_PYTHON=.venv/bin/python go run ./cmd/repopilot analyze . --output analysis.json
REPOPILOT_PYTHON=.venv/bin/python go run ./cmd/repopilot analyze https://github.com/pallets/itsdangerous --output analysis.json
REPOPILOT_PYTHON=.venv/bin/python go run ./cmd/repopilot docs .
```

No repository code is executed by the analyzer. The JSON contains source paths and line numbers, language detection, symbols, imports, and a deterministic onboarding summary. GitHub output also records the analyzed commit SHA. The scanner skips common generated and sensitive files, enforces file and byte limits, and does not follow symlinks. Review the limitations before analyzing untrusted input.

## Design

The current container packages React, Go and Python into one local service. The planned architecture separates the analysis worker and adds PostgreSQL, Redis and optional Ollama. Static analysis is the base; AI explanations are optional. [ARCHITECTURE.md](ARCHITECTURE.md) records service boundaries, and [docs/PRODUCT_REQUIREMENTS.md](docs/PRODUCT_REQUIREMENTS.md) defines the MVP.

Supported static syntax extraction: Python, JavaScript, TypeScript/TSX and Go. Literal local Python and JavaScript/TypeScript imports are resolved to files when unambiguous. Framework-specific API and database extraction is still planned.

## Contributing and license

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md). Original project code is licensed under Apache-2.0; see [LICENSE](LICENSE).

For a step-by-step browser check, see [docs/MANUAL_TEST.md](docs/MANUAL_TEST.md).
