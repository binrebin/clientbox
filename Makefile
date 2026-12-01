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
GOVULNCHECK := go run golang.org/x/vuln/cmd/govulncheck@v1.10.0
# Module directories, relative to $(BACKEND). gen and libs come first: services depend on them.
GO_MODULES := $(patsubst $(BACKEND)/%/go.mod,%,$(wildcard $(BACKEND)/gen/go/go.mod $(BACKEND)/libs/go/go.mod $(BACKEND)/services/*/go.mod))
export NEXT_TELEMETRY_DISABLED := 1

# Limit compose and image targets to some services: make build S="crm reviews"
S ?=
COMPOSE := docker compose

# Image names match the Helm chart: <registry>/<name>:<tag>.
GO_SERVICES := gateway orchestrator crm reviews catalog-api notifier
ML_PODS := vad denoise lid asr nlu llm tts
WEB_APPS := catalog vendor
ALL_IMAGES := $(GO_SERVICES) $(addprefix ml-,$(ML_PODS)) $(addprefix web-,$(WEB_APPS))
IMAGES ?= $(if $(S),$(S),$(ALL_IMAGES))

# ECR. Mumbai by default (data residency). The account is read from AWS unless set.
AWS_REGION ?= ap-south-1
AWS_ACCOUNT_ID ?=
ECR_PREFIX ?= voicecrm
PLATFORM ?= linux/amd64
TAG ?= $(shell git rev-parse --short=12 HEAD)
# Shell snippet: sets $$registry when a recipe runs, never while make reads this file.
ECR_REGISTRY_SH = account="$(AWS_ACCOUNT_ID)"; \
	[ -n "$$account" ] || account="$$(aws sts get-caller-identity --query Account --output text)" || exit 1; \
	registry="$$account.dkr.ecr.$(AWS_REGION).amazonaws.com"

# Deploy on this host with images from a registry.
DEPLOY_ENV ?= .env.deploy
DEPLOY_FILES := -f docker-compose.yml -f deploy/compose.images.yml
DEPLOY_COMPOSE := IMAGE_TAG="$(TAG)" $(COMPOSE) --env-file $(DEPLOY_ENV) $(DEPLOY_FILES)

.DEFAULT_GOAL := help
.PHONY: help proto proto-lint test test-go test-ml test-web lint lint-go lint-ml build-web helm-check demo eval \
	build up down restart logs ps smoke smoke-up compose-config \
	ecr-check ecr-login ecr-create ecr-build ecr-push \
	deploy-check deploy deploy-ps deploy-logs deploy-down \
	outdated vuln update update-go update-py update-web \
	clean clean-deps clean-docker clean-data distclean

help: ## List the commands
	@awk 'BEGIN {FS = ":.*## "} /^##@/ {printf "\n%s\n", substr($$0, 5)} /^[a-zA-Z0-9_-]+:.*## / {printf "  %-16s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

##@ Code, tests and checks

$(BACKEND)/.bin/protoc-gen-go:
	GOBIN=$(CURDIR)/$(BACKEND)/.bin go install google.golang.org/protobuf/cmd/protoc-gen-go@v1.36.12

$(BACKEND)/.bin/protoc-gen-go-grpc:
	GOBIN=$(CURDIR)/$(BACKEND)/.bin go install google.golang.org/grpc/cmd/protoc-gen-go-grpc@v1.5.1

proto: $(BACKEND)/.bin/protoc-gen-go $(BACKEND)/.bin/protoc-gen-go-grpc ## Regenerate gRPC code from the protos
	cd $(BACKEND) && PATH="$(CURDIR)/$(BACKEND)/.bin:$$PATH" $(BUF) generate
	mkdir -p $(BACKEND)/ml/common/gen
	cd $(BACKEND)/ml && uv run python -m grpc_tools.protoc -I ../proto --python_out=common/gen \
	  --grpc_python_out=common/gen voicecrm/v1/feedback.proto voicecrm/v1/nlu.proto

proto-lint: ## Check the protos
	cd $(BACKEND) && $(BUF) lint

test: test-go test-ml test-web ## All Go, Python and web tests

# Starts a throwaway Postgres unless TEST_DATABASE_URL is set.
test-go: ## Go tests with a throwaway Postgres
	cd $(BACKEND) && scripts/test_go.sh $(GO_PKGS)

test-ml: ## Python tests and model registry check
	cd $(BACKEND)/ml && uv run pytest -q
	cd $(BACKEND)/ml && uv run python ../scripts/check_registry.py

.PHONY: check-node
check-node:
	@node -e 'process.exit(+process.versions.node.split(".")[0] >= 22 ? 0 : 1)' || (echo "Node 22+ is required. Run: nvm use 24"; exit 1)

$(WEB)/node_modules: $(WEB)/package-lock.json | check-node
	cd $(WEB) && npm ci
	@touch $@

test-web: check-node $(WEB)/node_modules ## Web tests and type check
	cd $(WEB) && npm test && npm run typecheck

build-web: check-node $(WEB)/node_modules ## Production build of both web apps
	cd $(WEB) && npm run build

lint: proto-lint lint-go lint-ml helm-check ## All linters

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

##@ Local stack (Docker Compose). Add S="<services>" to limit most of these
build: ## Build the Compose images
	$(COMPOSE) build $(S)

up: ## Build, start and wait until healthy
	$(COMPOSE) up -d --build --wait --wait-timeout 300 $(S)

down: ## Stop the stack and keep its data
	$(COMPOSE) down

restart: ## Restart containers without rebuilding
	$(COMPOSE) restart $(S)

logs: ## Follow logs
	$(COMPOSE) logs -f --tail=100 $(S)

# The smoke test needs live website data, the pool, the call simulator and fast delivery.
SMOKE_ENV := CATALOG_API_URL=http://catalog-api:8085 CALL_POOL_ENABLED=true CALL_SIM_ENABLED=true \
	NOTIFY_POLL_SECONDS=2 NOTIFY_SUMMARY_SECONDS=5

smoke-up: ## Start the stack in smoke-test mode (local only; `make up` switches back)
	$(SMOKE_ENV) $(MAKE) up

smoke: ## End-to-end check on a smoke-up stack (writes demo records)
	python3 $(BACKEND)/scripts/smoke.py

ps: ## Show container status
	$(COMPOSE) ps

compose-config: ## Check that the Compose file is valid
	$(COMPOSE) config --quiet

##@ Images and Amazon ECR (AWS_REGION, AWS_ACCOUNT_ID, ECR_PREFIX, TAG, S)
ecr-check:
	@command -v aws >/dev/null || { echo "The AWS CLI is required."; exit 1; }
	@[ -n "$(TAG)" ] || { echo "TAG is empty."; exit 1; }
	@bad="$(filter-out $(ALL_IMAGES),$(IMAGES))"; [ -z "$$bad" ] || { echo "Unknown image: $$bad (choose from: $(ALL_IMAGES))"; exit 1; }

ecr-login: ecr-check ## Log Docker in to ECR
	@$(ECR_REGISTRY_SH); \
	aws ecr get-login-password --region $(AWS_REGION) | docker login --username AWS --password-stdin "$$registry"

ecr-create: ecr-check ## Create missing ECR repositories (changes your AWS account)
	@for name in $(IMAGES); do repo="$(ECR_PREFIX)/$$name"; \
	  if aws ecr describe-repositories --region $(AWS_REGION) --repository-names "$$repo" >/dev/null 2>&1; then echo "exists  $$repo"; \
	  else aws ecr create-repository --region $(AWS_REGION) --repository-name "$$repo" \
	    --image-scanning-configuration scanOnPush=true --image-tag-mutability IMMUTABLE >/dev/null || exit 1; echo "created $$repo"; fi; \
	done

# image_args(name): the Dockerfile, build argument and context of one image.
image_args = $(if $(filter ml-%,$(1)),-f $(BACKEND)/ml/Dockerfile --build-arg POD=$(patsubst ml-%,%,$(1)) $(BACKEND),\
	$(if $(filter web-%,$(1)),-f $(WEB)/Dockerfile --build-arg APP=$(patsubst web-%,%,$(1)) $(WEB),\
	-f $(BACKEND)/services/Dockerfile --build-arg SERVICE=$(1) $(BACKEND)))

ecr-build-%: ecr-check
	@$(ECR_REGISTRY_SH); \
	image="$$registry/$(ECR_PREFIX)/$*:$(TAG)"; echo "build $$image"; \
	docker build --platform $(PLATFORM) -t "$$image" $(call image_args,$*)

ecr-build: ecr-check $(addprefix ecr-build-,$(IMAGES)) ## Build images tagged for ECR

# A tag is the commit it was built from, so uncommitted changes are refused.
ecr-push: ecr-check ## Build and push images to ECR
	@[ "$(ALLOW_DIRTY)" = 1 ] || [ -z "$$(git status --porcelain -- $(BACKEND) $(WEB))" ] || \
	  { echo "Uncommitted changes in $(BACKEND)/ or $(WEB)/. Commit them, or set ALLOW_DIRTY=1 with your own TAG."; exit 1; }
	$(MAKE) ecr-login
	$(MAKE) ecr-build
	@$(ECR_REGISTRY_SH); \
	for name in $(IMAGES); do docker push "$$registry/$(ECR_PREFIX)/$$name:$(TAG)" || exit 1; done

##@ Deploy on this host from ECR (DEPLOY_ENV, TAG). Private hosts only: no TLS yet
# IMAGE_REGISTRY comes from DEPLOY_ENV. The resolved config is checked, so a value
# from your shell cannot slip past, and it is never printed.
deploy-check: ## Refuse missing settings or development secrets
	@[ -f "$(DEPLOY_ENV)" ] || { echo "Create $(DEPLOY_ENV) from deploy/env.deploy.example."; exit 1; }
	@config="$$($(DEPLOY_COMPOSE) config)" || exit 1; \
	if grep -qE 'voicecrm-local|crm-local|reviews-local|notify-local|local-token-|dm9pY2Vjcm0tbG9jYWwt' <<<"$$config"; then \
	  echo "Refusing: a development password or key is in use. Set every secret in $(DEPLOY_ENV)."; exit 1; fi; \
	if grep -qE 'TEST_PAGE_ENABLED: "?true' <<<"$$config"; then echo "Refusing: TEST_PAGE_ENABLED is true."; exit 1; fi; \
	if grep -qE 'CALL_SIM_ENABLED: "?true' <<<"$$config"; then echo "Refusing: CALL_SIM_ENABLED is true."; exit 1; fi; \
	echo "deploy settings look safe for tag $(TAG)"

deploy: deploy-check ## Pull images and start or update the stack
	@registry="$$($(DEPLOY_COMPOSE) config | sed -n 's|^ *image: \([^/]*\.dkr\.ecr\.[^/]*\)/.*|\1|p' | head -1)"; \
	if [ -n "$$registry" ]; then region="$$(cut -d. -f4 <<<"$$registry")"; \
	  aws ecr get-login-password --region "$$region" | docker login --username AWS --password-stdin "$$registry" || exit 1; fi
	$(DEPLOY_COMPOSE) pull
	$(DEPLOY_COMPOSE) up -d --no-build --remove-orphans --wait --wait-timeout 300

deploy-ps: ## Status of the deployed stack
	$(DEPLOY_COMPOSE) ps

deploy-logs: ## Follow logs of the deployed stack
	$(DEPLOY_COMPOSE) logs -f --tail=100 $(S)

deploy-down: ## Stop the deployed stack and keep its data
	$(DEPLOY_COMPOSE) down

##@ Libraries. Updates change lock files: review the diff, then run make lint test build-web
outdated: check-node ## Show available updates, change nothing
	@echo "== Go (direct)"; cd $(BACKEND) && for m in $(GO_MODULES); do \
	  (cd $$m && GOWORK=off go list -m -u -f '{{if and .Update (not .Indirect)}}{{.Path}} {{.Version}} -> {{.Update.Version}}{{end}}' all) || exit 1; \
	done | sed '/^$$/d' | sort -u
	@echo "== Python"; cd $(BACKEND)/ml && uv lock --upgrade --dry-run
	@echo "== Web"; cd $(WEB) && { npm outdated || true; }

vuln: check-node ## Known vulnerabilities in Go and web libraries
	@failed=0; for m in $(GO_MODULES); do echo "== $$m"; (cd $(BACKEND) && $(GOVULNCHECK) -C $$m ./...) || failed=1; done; \
	  echo "== web"; (cd $(WEB) && npm audit) || failed=1; exit $$failed

update: update-go update-py update-web ## Update Go, Python and web libraries

update-go: ## Update Go modules to the newest minor and patch versions
	cd $(BACKEND) && for m in $(GO_MODULES); do echo "== $$m"; \
	  (cd $$m && GOWORK=off go get -u -t ./... && GOWORK=off go mod tidy) || exit 1; done
	cd $(BACKEND) && go work sync

# New grpcio-tools can change generated code, and CI checks that it is current.
update-py: ## Update Python libraries within pyproject.toml limits
	cd $(BACKEND)/ml && uv lock --upgrade && uv sync
	$(MAKE) proto

update-web: check-node ## Update web libraries within package.json ranges
	cd $(WEB) && npm update

##@ Cleaning. None of these touch .env files, pitch/ or video/
clean: ## Remove build output and caches
	rm -rf $(WEB)/catalog/.next $(WEB)/vendor/.next $(WEB)/catalog/public/maplibre
	rm -f $(WEB)/*/next-env.d.ts $(WEB)/*/tsconfig.tsbuildinfo
	find $(BACKEND) -path $(BACKEND)/ml/.venv -prune -o -type d \( -name __pycache__ -o -name .pytest_cache -o -name .ruff_cache \) -prune -exec rm -rf {} +
	rm -rf $(BACKEND)/eval/reports
	rm -rf Android/.gradle Android/.kotlin Android/build Android/app/build Apple/GloveBoxCore/.build

clean-deps: ## Remove installed dependencies and downloaded tools
	rm -rf $(WEB)/node_modules $(WEB)/*/node_modules $(BACKEND)/ml/.venv $(BACKEND)/.bin

clean-docker: ## Stop the local stack and remove the images it built
	$(COMPOSE) down --rmi local --remove-orphans

clean-data: ## DELETE the local database and other volumes (needs CONFIRM=yes)
	@[ "$(CONFIRM)" = yes ] || { echo "This deletes the local database. Run: make clean-data CONFIRM=yes"; exit 1; }
	$(COMPOSE) down --volumes --remove-orphans

distclean: clean clean-deps clean-docker ## clean, clean-deps and clean-docker (keeps data)

##@ Not built yet
demo eval:
	@echo "'make $@' arrives with milestone $(if $(filter eval,$@),M1,M6)"; exit 1
