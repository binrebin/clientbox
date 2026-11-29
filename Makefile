SHELL := /bin/bash
BUF := go run github.com/bufbuild/buf/cmd/buf@v1.57.2
HELM := go run helm.sh/helm/v3/cmd/helm@v3.19.0
KUBECONFORM := go run github.com/yannh/kubeconform/cmd/kubeconform@v0.7.0
STATICCHECK := go run honnef.co/go/tools/cmd/staticcheck@latest
GO_PKGS := $(patsubst %/go.mod,./%/...,$(wildcard libs/go/go.mod services/*/go.mod gen/go/go.mod))
CHART := deploy/helm/voicecrm
export NEXT_TELEMETRY_DISABLED := 1

.PHONY: proto proto-lint test test-go test-ml test-web lint lint-go lint-ml build-web helm-check up down ps demo eval

.bin/protoc-gen-go:
	GOBIN=$(CURDIR)/.bin go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12

.bin/protoc-gen-go-grpc:
	GOBIN=$(CURDIR)/.bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

proto: .bin/protoc-gen-go .bin/protoc-gen-go-grpc
	PATH="$(CURDIR)/.bin:$$PATH" $(BUF) generate
	mkdir -p ml/common/gen
	cd ml && uv run python -m grpc_tools.protoc -I ../proto --python_out=common/gen \
	  --grpc_python_out=common/gen voicecrm/v1/feedback.proto voicecrm/v1/nlu.proto

proto-lint:
	$(BUF) lint

test: test-go test-ml test-web

# Starts a throwaway Postgres unless TEST_DATABASE_URL is set.
test-go:
	scripts/test_go.sh $(GO_PKGS)

test-ml:
	cd ml && uv run pytest -q
	cd ml && uv run python ../scripts/check_registry.py

.PHONY: check-node
check-node:
	@node -e 'process.exit(+process.versions.node.split(".")[0] >= 22 ? 0 : 1)' || (echo "Node 22+ is required. Run: nvm use 24"; exit 1)

web/node_modules: web/package-lock.json | check-node
	cd web && npm ci
	@touch $@

test-web: check-node web/node_modules
	cd web && npm test && npm run typecheck

build-web: check-node web/node_modules
	cd web && npm run build

lint: proto-lint lint-go lint-ml helm-check

lint-go:
	@out="$$(gofmt -l libs services)"; [ -z "$$out" ] || { echo "gofmt needed: $$out"; exit 1; }
	go vet $(GO_PKGS)
	$(STATICCHECK) $(GO_PKGS)

lint-ml:
	cd ml && uv run ruff check . ../scripts && uv run ruff format --check . ../scripts

helm-check:
	$(HELM) lint $(CHART)
	set -o pipefail; $(HELM) template vc $(CHART) | $(KUBECONFORM) -strict -summary
	set -o pipefail; $(HELM) template vc $(CHART) --set gpu.enabled=true | $(KUBECONFORM) -strict -summary

up:
	docker compose up -d --build --wait --wait-timeout 300

down:
	docker compose down

ps:
	docker compose ps

demo eval:
	@echo "'make $@' arrives with milestone $(if $(filter eval,$@),M1,M6)"; exit 1
