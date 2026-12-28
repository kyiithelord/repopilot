.PHONY: test build-web analyze compose-config

test:
	go test ./...
	PYTHONPATH=services/analyzer python3 -m unittest discover -s services/analyzer/tests

build-web:
	npm run build --prefix apps/web

analyze:
	PYTHONPATH=services/analyzer python3 -m repopilot analyze examples/four-languages

compose-config:
	docker compose config --quiet
