# Contributing

RepoPilot is in early development. Please open an issue describing the problem and an example repository before large changes. Keep changes source-backed and narrow enough to review.

## Development setup

Install Go 1.23+, Python 3.12+, Node 22+ and Docker Compose. From the repository root:

```sh
python3 -m venv .venv
.venv/bin/pip install -r services/analyzer/requirements.txt
npm ci --prefix apps/web
go test ./...
PYTHONPATH=services/analyzer .venv/bin/python -m unittest discover -s services/analyzer/tests
npm run build --prefix apps/web
```

Run `REPOPILOT_PYTHON=.venv/bin/python go run ./cmd/repopilot serve --source-root .` and `npm run dev --prefix apps/web`, then visit `http://localhost:3000`. Or use `docker compose up --build` for a single-container local deployment.

## Contribution rules

- Add original, small fixtures for parser behavior. Tests should verify evidence and uncertainty, not only counts.
- Never execute imported repository code or add automatic package installation during analysis.
- Label inferred and unresolved relationships accurately. Do not invent endpoints or schemas.
- Keep source paths relative to the analyzed root and record line ranges.
- Run the relevant tests and update `IMPLEMENTATION_STATUS.md` for product changes.
- Do not include secrets or private repository samples in issues or pull requests.

The initial parser uses a small declaration map in `services/analyzer/repopilot/core.py`. A formal plugin API remains a planned milestone; coordinate significant extensions in an issue first.
