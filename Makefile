TOOLS_DIR := tools
ACTORBLOCK_BIN := $(CURDIR)/$(TOOLS_DIR)/bin/actorblock
ACTORBLOCK_BASELINE := $(TOOLS_DIR)/actorblock_baseline.txt

export GOWORK := off

.PHONY: unit unit-race vet fmt-check tidy-check actorblock-test actorblock-build actorblock-check lint

unit: #? Run unit tests.
	go test -count=1 ./...

unit-race: #? Run unit tests with the race detector.
	go test -race -count=1 ./...

vet: #? Run go vet.
	go vet ./...

fmt-check: #? Fail if any file is not gofmt formatted.
	@test -z "$$(gofmt -l .)" || (gofmt -l . && exit 1)

tidy-check: #? Fail if go.mod or go.sum of either module is not tidy.
	go mod tidy && git diff --exit-code go.mod go.sum
	cd $(TOOLS_DIR) && go mod tidy && git diff --exit-code go.mod go.sum

actorblock-test: #? Test the actorblock analyzer.
	cd $(TOOLS_DIR) && go vet ./... && go test -count=1 ./...

actorblock-build: #? Build the actorblock analyzer.
	cd $(TOOLS_DIR) && CGO_ENABLED=0 go build -o $(ACTORBLOCK_BIN) ./cmd/actorblock

actorblock-check: actorblock-test actorblock-build #? Fail on actor turns that can block, or on stale baseline entries.
	$(ACTORBLOCK_BIN) -baseline $(ACTORBLOCK_BASELINE) ./...

lint: fmt-check vet actorblock-check #? Run static checks.
