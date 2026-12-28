FROM node:22-alpine AS web
WORKDIR /build
COPY apps/web/package.json apps/web/package-lock.json ./
RUN npm ci --ignore-scripts
COPY apps/web/ ./
RUN npm run build

FROM golang:1.27-alpine AS api
WORKDIR /build
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
RUN CGO_ENABLED=0 go build -trimpath -o /repopilot ./cmd/repopilot

FROM python:3.12-slim
ENV PYTHONDONTWRITEBYTECODE=1 \
    REPOPILOT_ANALYZER_PATH=/opt/repopilot/analyzer \
    REPOPILOT_WEB_DIST=/opt/repopilot/web \
    REPOPILOT_PYTHON=/usr/local/bin/python
WORKDIR /opt/repopilot
RUN apt-get update && apt-get install -y --no-install-recommends git ca-certificates && rm -rf /var/lib/apt/lists/*
COPY services/analyzer/requirements.txt ./requirements.txt
RUN pip install --no-cache-dir -r requirements.txt && useradd --system --uid 10001 --create-home repopilot
COPY services/analyzer/repopilot/ ./analyzer/repopilot/
COPY --from=web /build/dist ./web/
COPY --from=api /repopilot /usr/local/bin/repopilot
USER 10001:10001
EXPOSE 3000
ENTRYPOINT ["repopilot", "serve", "--addr", "0.0.0.0:3000", "--source-root", "/sources"]
