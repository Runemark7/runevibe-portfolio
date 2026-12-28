.PHONY: dev test test-backend test-frontend generate generate-go generate-ts check-generated lint lint-backend lint-frontend lint-chart

COMPOSE = docker compose
CHART = deploy/charts/runevibe-portfolio
# Keep in step with the golangci-lint version in .github/workflows/ci.yml.
GOLANGCI_LINT = go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0
KUBECONFORM = go run github.com/yannh/kubeconform/cmd/kubeconform@v0.8.0
# Go never proxies loopback, so httptest still works and external HTTP is refused.
NO_EXTERNAL_HTTP = HTTP_PROXY=http://127.0.0.1:1 HTTPS_PROXY=http://127.0.0.1:1 NO_PROXY= no_proxy=

dev:
	$(COMPOSE) up --build

test: test-backend test-frontend

test-backend:
	cd backend && go mod download && $(NO_EXTERNAL_HTTP) go test ./...

test-frontend:
	cd frontend && npm test

lint: lint-backend lint-frontend lint-chart

lint-backend:
	cd backend && go mod tidy -diff && $(GOLANGCI_LINT) run ./...

lint-frontend:
	cd frontend && npm run lint && npm run typecheck

lint-chart:
	helm lint --strict $(CHART) -f $(CHART)/values-prod.yaml
	helm template runevibe-portfolio $(CHART) -f $(CHART)/values-prod.yaml | $(KUBECONFORM) -strict -summary

generate: generate-go generate-ts

generate-go:
	cd backend && go tool oapi-codegen -config oapi-codegen.yaml ../api/openapi.yaml

generate-ts:
	cd frontend && npm run generate:api

check-generated: generate
	git diff --exit-code -- backend/internal/adapters/http/openapi/server.gen.go frontend/src/api/schema.d.ts
