# Manual test: current local slice

Run these commands from the RepoPilot workspace root. They start the verified local Go server and built React app on `127.0.0.1:8081`.

```sh
python3 -m venv .venv
.venv/bin/pip install -r services/analyzer/requirements.txt
npm ci --prefix apps/web --ignore-scripts
npm run build --prefix apps/web
go run ./cmd/repopilot serve --addr 127.0.0.1:8081 --source-root .
```

In a browser, open `http://127.0.0.1:8081`.

The server now finds `.venv/bin/python` and `apps/web/dist` automatically when started from this workspace root. If a server is already running on port 8081, stop it with Ctrl+C before restarting with the command above.

1. Enter `examples/four-languages` and select **Analyze repository**. Expect **4 analyzed files**, a graph with **21 nodes and 20 edges**, and no AI key prompt.
2. Select `app.py` in the left panel. Its source should appear as text. Select a graph node to inspect its path and line range on the right, then select **Open source**.
3. Open **Onboarding**. It should list the four languages, suggested files and extracted symbols with `path:line` references.
4. Select **Delete result**. The workspace should return to the welcome view.
5. If outbound GitHub HTTPS works, analyze `https://github.com/pallets/itsdangerous`. The analysis should show real Python files. The Go CLI can show the exact imported commit:

```sh
REPOPILOT_PYTHON="$PWD/.venv/bin/python" go run ./cmd/repopilot analyze https://github.com/pallets/itsdangerous --output /tmp/repopilot-github.json
python3 -c 'import json; x=json.load(open("/tmp/repopilot-github.json")); print(x["git_commit_sha"], len(x["files"]))'
```

Stop the local server with Ctrl+C. To run automated checks separately:

```sh
go test ./...
PYTHONPATH=services/analyzer .venv/bin/python -m unittest discover -s services/analyzer/tests -v
npm run build --prefix apps/web
docker compose config --quiet
```

`docker compose up -d --build` is the intended container path. On this development host, Docker build containers could not resolve dependency registries; `docker build --network=host -t repopilot-repopilot .` completed, and the container passed internal health and API smoke checks. The published Docker port did not return a response from the host shell here, so the local server steps above are the verified browser path for this environment.
