# Runnel-Plugin "einvoice". Ziele: make build | test | lint | fuzz | bench | dist | runnel-test
GOLANGCI_LINT_VERSION   := v2.15.0
CYCLONEDX_GOMOD_VERSION := v1.12.0
CYCLONEDX_GOMOD         := bin/tools/$(CYCLONEDX_GOMOD_VERSION)/cyclonedx-gomod
# Ohne passendes golangci-lint im PATH: make lint GOLANGCI_LINT=bin/tools/golangci-lint
GOLANGCI_LINT ?= golangci-lint
FUZZTIME      ?= 30s
# Runnel für die Tests gegen den Host, z. B. RUNNEL_BIN=../runnel/bin/runnel
RUNNEL_BIN    ?=

.PHONY: build test lint fmt fuzz bench dist notices runnel-test clean

## build: Plugin für dieses System nach bin/ bauen
build:
	CGO_ENABLED=0 go build -trimpath -o bin/einvoice$(shell go env GOEXE) .

## test: alle Tests mit Race-Detector (Tests gegen Runnel nur mit RUNNEL_BIN)
test:
	RUNNEL_BIN=$(RUNNEL_BIN) go test -race ./...

## lint: golangci-lint für Linux- und Windows-Code
lint:
	$(GOLANGCI_LINT) run ./...
	GOOS=windows $(GOLANGCI_LINT) run ./...

## fmt: Quelltext formatieren
fmt:
	$(GOLANGCI_LINT) fmt ./...

## fuzz: alle Fuzz-Ziele (Fuzz…) aller Pakete nacheinander, je FUZZTIME
fuzz:
	FUZZTIME=$(FUZZTIME) scripts/fuzz.sh

## bench: Benchmarks
bench:
	go test -run '^$$' -bench . -benchmem ./...

## dist: Release-Archive mit Lizenzhinweisen, SBOMs (CycloneDX) und SHA256SUMS nach dist/
dist: $(CYCLONEDX_GOMOD)
	CYCLONEDX_GOMOD=$(CURDIR)/$(CYCLONEDX_GOMOD) scripts/dist.sh

## notices: Lizenzhinweise der eingebauten Abhängigkeiten ausgeben
notices:
	@scripts/third-party-notices.sh

## runnel-test: nur die Tests gegen Runnel (RUNNEL_BIN nötig)
runnel-test:
	@test -n "$(RUNNEL_BIN)" || (echo "set RUNNEL_BIN to the runnel program" && exit 2)
	RUNNEL_BIN=$(abspath $(RUNNEL_BIN)) go test -count=1 -run WithRunnel ./...

clean:
	rm -rf bin dist

bin/tools/golangci-lint:
	GOBIN=$(CURDIR)/bin/tools go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

$(CYCLONEDX_GOMOD):
	GOBIN=$(CURDIR)/$(dir $@) go install github.com/CycloneDX/cyclonedx-gomod/cmd/cyclonedx-gomod@$(CYCLONEDX_GOMOD_VERSION)
