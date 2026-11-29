SHELL := /bin/bash
BUF := go run github.com/bufbuild/buf/cmd/buf@v1.57.2
HELM := go run helm.sh/helm/v3/cmd/helm@v3.19.0
KUBECONFORM := go run github.com/yannh/kubeconform/cmd/kubeconform@v0.7.0
STATICCHECK := go run honnef.co/go/tools/cmd/staticcheck@latest
BACKEND := Backend
WEB := WebFrontend
# Go packages, relative to $(BACKEND), where go.work lives.
GO_PKGS := $(patsubst $(BACKEND)/%/go.mod,./%/...,$(wildcard $(BACKEND)/libs/go/go.mod $(BACKEND)/services/*/go.mod $(BACKEND)/gen/go/go.mod))
CHART := deploy/helm/voicecrm
export NEXT_TELEMETRY_DISABLED := 1

.PHONY: proto proto-lint test test-go test-ml test-web lint lint-go lint-ml build-web helm-check up down ps demo eval

$(BACKEND)/.bin/protoc-gen-go:
	GOBIN=$(CURDIR)/$(BACKEND)/.bin go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12

$(BACKEND)/.bin/protoc-gen-go-grpc:
	GOBIN=$(CURDIR)/$(BACKEND)/.bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

proto: $(BACKEND)/.bin/protoc-gen-go $(BACKEND)/.bin/protoc-gen-go-grpc
	cd $(BACKEND) && PATH="$(CURDIR)/$(BACKEND)/.bin:$$PATH" $(BUF) generate
	mkdir -p $(BACKEND)/ml/common/gen
	cd $(BACKEND)/ml && uv run python -m grpc_tools.protoc -I ../proto --python_out=common/gen \
	  --grpc_python_out=common/gen voicecrm/v1/feedback.proto voicecrm/v1/nlu.proto

proto-lint:
	cd $(BACKEND) && $(BUF) lint

test: test-go test-ml test-web

# Starts a throwaway Postgres unless TEST_DATABASE_URL is set.
test-go:
	cd $(BACKEND) && scripts/test_go.sh $(GO_PKGS)

test-ml:
	cd $(BACKEND)/ml && uv run pytest -q
	cd $(BACKEND)/ml && uv run python ../scripts/check_registry.py

.PHONY: check-node
check-node:
	@node -e 'process.exit(+process.versions.node.split(".")[0] >= 22 ? 0 : 1)' || (echo "Node 22+ is required. Run: nvm use 24"; exit 1)

$(WEB)/node_modules: $(WEB)/package-lock.json | check-node
	cd $(WEB) && npm ci
	@touch $@

test-web: check-node $(WEB)/node_modules
	cd $(WEB) && npm test && npm run typecheck

build-web: check-node $(WEB)/node_modules
	cd $(WEB) && npm run build

lint: proto-lint lint-go lint-ml helm-check

lint-go:
	@out="$$(gofmt -l $(BACKEND)/libs $(BACKEND)/services)"; [ -z "$$out" ] || { echo "gofmt needed: $$out"; exit 1; }
	cd $(BACKEND) && go vet $(GO_PKGS)
	cd $(BACKEND) && $(STATICCHECK) $(GO_PKGS)

lint-ml:
	cd $(BACKEND)/ml && uv run ruff check . ../scripts && uv run ruff format --check . ../scripts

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
