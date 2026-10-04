.PHONY: run build build-backup build-darwin-arm64 build-darwin-amd64 build-darwin-universal frontend-build frontend-dev dev lint vuln govulncheck check security-findings \
        docker-build docker-push sbom sbom-backend sbom-frontend sbom-clean grype grype-image tools-install release

FRONTEND_DIR    := frontend

DOCKER_IMAGE    := kita-springer
DOCKER_TAG      := latest
DOCKER_PLATFORM := linux/amd64

SBOM_DIR        := sbom
GOBIN           := $(shell go env GOPATH)/bin
CYCLONEDX_GOMOD := $(shell command -v cyclonedx-gomod 2>/dev/null || echo $(GOBIN)/cyclonedx-gomod)
GRYPE           := $(shell command -v grype 2>/dev/null || echo $(GOBIN)/grype)
GH              := $(shell command -v gh 2>/dev/null || echo /opt/homebrew/bin/gh)

run:
	go run ./cmd/server

build:
	go build -o bin/kita-springer ./cmd/server

build-backup:
	go build -o bin/kita-springer-backup ./cmd/backup

build-darwin-arm64:
	GOOS=darwin GOARCH=arm64 go build -o bin/kita-springer-darwin-arm64 ./cmd/server

build-darwin-amd64:
	GOOS=darwin GOARCH=amd64 go build -o bin/kita-springer-darwin-amd64 ./cmd/server

# Universal Binary für Intel- und Apple-Silicon-Macs (benötigt lipo, ist auf macOS vorinstalliert).
build-darwin-universal: build-darwin-arm64 build-darwin-amd64
	lipo -create -output bin/kita-springer-darwin-universal \
		bin/kita-springer-darwin-arm64 \
		bin/kita-springer-darwin-amd64

frontend-build:
	cd frontend && npm run build

frontend-dev:
	cd frontend && npm run dev

# Full dev workflow: backend + frontend in parallel
dev:
	@echo "Starting backend on :9092 and frontend dev server on :5173"
	@trap 'kill 0' INT; \
	  go run ./cmd/server & \
	  cd frontend && npm run dev & \
	  wait

# Static analysis: vet + staticcheck + go.mod cleanliness.
# Uses `go run` so contributors don't need staticcheck installed globally.
lint:
	go vet ./...
	go run honnef.co/go/tools/cmd/staticcheck@latest ./...
	@cp go.mod go.mod.bak; cp go.sum go.sum.bak; \
	  go mod tidy; \
	  diff -q go.mod go.mod.bak >/dev/null && diff -q go.sum go.sum.bak >/dev/null; \
	  ec=$$?; mv go.mod.bak go.mod; mv go.sum.bak go.sum; \
	  if [ $$ec -ne 0 ]; then echo "go.mod/go.sum not tidy — run 'go mod tidy' and commit"; exit 1; fi

# ── Vulnerability-Scan (govulncheck) ──────────────────────────────────────────
# Prüft den Go-Code gegen die Go-Vulnerability-DB (vuln.go.dev). Anders als Grype
# meldet govulncheck nur Schwachstellen, deren betroffene Funktionen tatsächlich
# aus unserem Code erreichbar sind; prüft zusätzlich die Go-Standardbibliothek
# der lokalen Toolchain. Exit-Code ≠ 0 bei Funden.
# Per `go run …@latest` statt installiertem Binary: wird immer mit der aktuellen
# Go-Toolchain gebaut (ein mit älterem Go gebautes govulncheck scheitert nach
# Go-Updates an "mismatch between the Go version") und nutzt stets die neueste
# Version. Der Build wird vom Go-Cache wiederverwendet.
govulncheck:
	go run golang.org/x/vuln/cmd/govulncheck@latest ./...

# Alias (bestehender Name, von `check` genutzt).
vuln: govulncheck

# Composite quality gate — same checks the CI runs.
check: lint vuln

# ── Docker (linux/amd64) ──────────────────────────────────────────────────────

# Lokales Image bauen (single-arch), z.B. damit grype-image es scannen kann.
docker-build:
	docker buildx build --platform $(DOCKER_PLATFORM) \
		-t $(DOCKER_IMAGE):$(DOCKER_TAG) \
		--load .

# Multi-Arch-Image (linux/amd64 + linux/arm64) nach ghcr.io pushen,
# Tags: :latest und :<short-git-sha>. Voraussetzung: `docker login ghcr.io`
# mit PAT (write:packages). Override: IMAGE=ghcr.io/foo/bar make docker-push
docker-push:
	./scripts/docker-push.sh

# ── SBOM (CycloneDX) ──────────────────────────────────────────────────────────
# Erzeugt zwei separate CycloneDX-SBOMs (Backend + Frontend) unter sbom/.
# Backend = cmd/server (das, was tatsächlich ins Docker-Image kommt).

sbom: sbom-backend sbom-frontend

# Backend: nur die Module, die wirklich ins Server-Binary gelinkt werden.
sbom-backend:
	@mkdir -p $(SBOM_DIR)
	$(CYCLONEDX_GOMOD) app -json \
		-output $(SBOM_DIR)/backend.cdx.json \
		-main cmd/server \
		-licenses .

# Frontend: scannt node_modules. --ignore-npm-errors toleriert kleine
# npm-ls-Inkonsistenzen, ohne den Lauf abzubrechen.
sbom-frontend:
	@mkdir -p $(SBOM_DIR)
	cd $(FRONTEND_DIR) && npx --yes @cyclonedx/cyclonedx-npm \
		--ignore-npm-errors \
		--output-format JSON \
		--output-file $(CURDIR)/$(SBOM_DIR)/frontend.cdx.json

sbom-clean:
	rm -rf $(SBOM_DIR)

# ── Vulnerability-Scan (Grype) ────────────────────────────────────────────────
# Scannt beide CycloneDX-SBOMs. Frischt sie zuvor auf.
grype: sbom
	@echo "── Backend ──"
	$(GRYPE) sbom:$(SBOM_DIR)/backend.cdx.json
	@echo ""
	@echo "── Frontend ──"
	$(GRYPE) sbom:$(SBOM_DIR)/frontend.cdx.json

# Scannt das fertig gebaute Docker-Image direkt (inkl. Basisimage-Layer).
grype-image: docker-build
	$(GRYPE) $(DOCKER_IMAGE):$(DOCKER_TAG)

# Komfort: installiert die nötigen CLI-Tools (Grype kann zusätzlich via brew kommen).
tools-install:
	go install github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@latest
	go install github.com/anchore/grype/cmd/grype@latest

# ── Security-Findings aus GitHub (Workflow "Security") ────────────────────────
# Holt die Logs der fehlgeschlagenen Jobs des letzten abgeschlossenen Laufs auf
# main (oder RUN=<id>) per gh CLI und extrahiert die Grype-Tabellen. Ausgabe auf
# stdout und nach security-reports/run-<id>.txt. Voraussetzung: gh auth login.
# Wird vom Skill /security-triage genutzt.
#   make security-findings
#   make security-findings RUN=37140056679
RUN :=
security-findings:
	@GH=$(GH) scripts/security-findings.sh $(RUN)

# ── GitHub Release ────────────────────────────────────────────────────────────
# Cross-Plattform-Binaries bauen und als GitHub-Release veröffentlichen.
# Default: Tag muss auf HEAD liegen. Override via VERSION=… ; ALLOW_DIRTY=1 ;
# OVERWRITE=1. Details siehe scripts/release.sh.
release:
	./scripts/release.sh
