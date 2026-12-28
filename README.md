# RepoPilot

**Understand any codebase in minutes, not days.**

RepoPilot is an open-source, local-first code intelligence project. The first usable slice analyzes a local source tree without an AI key, extracts source-backed symbols and imports, and produces a versioned graph and onboarding summary. The longer-term product includes a browser explorer, repository import, framework intelligence, and optional local AI.

## Current status

This repository is under active construction. See [IMPLEMENTATION_STATUS.md](IMPLEMENTATION_STATUS.md) for verified capabilities and [ROADMAP.md](ROADMAP.md) for deferred work. Do not use it as a shared or internet-facing service yet.

## Local analysis

Requires Python 3.12+ and the dependencies in `services/analyzer/requirements.txt`.

```sh
python3 -m venv .venv
.venv/bin/pip install -r services/analyzer/requirements.txt
PYTHONPATH=services/analyzer .venv/bin/python -m repopilot analyze . --output analysis.json
```

No repository code is executed by the analyzer. The JSON contains source paths and line numbers, language detection, symbols, imports, and a deterministic onboarding summary. The scanner skips common generated and sensitive files, enforces file and byte limits, and does not follow symlinks. Review the limitations before analyzing untrusted input.

## Design

The intended system has a React web app, Go API and CLI, Python analysis service, PostgreSQL, Redis, and optional Ollama. Static analysis is the base; AI explanations are optional. [ARCHITECTURE.md](ARCHITECTURE.md) records service boundaries, and [docs/PRODUCT_REQUIREMENTS.md](docs/PRODUCT_REQUIREMENTS.md) defines the MVP.

## Contributing and license

See [CONTRIBUTING.md](CONTRIBUTING.md) and [SECURITY.md](SECURITY.md). Original project code is licensed under Apache-2.0; see [LICENSE](LICENSE).
