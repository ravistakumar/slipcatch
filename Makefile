# slipcatch: build, test and check the cases. Every Go command uses the local toolchain only, so it
# never downloads one. Go's own per-user build cache is used; inside a sandbox that cannot write it,
# set GOCACHE to a folder of your own (never a shared one such as /tmp/gocache).

GO  := GOTOOLCHAIN=local go
BIN := bin/slipcatch

.PHONY: build test fmt fmt-check vet lint check clean table table-check e2e links dist vulncheck demo demo-check

build:
	$(GO) build -trimpath -o $(BIN) ./cmd/slipcatch

test:
	$(GO) test ./...

fmt:
	gofmt -w .

fmt-check:
	@out="$$(gofmt -l .)"; if [ -n "$$out" ]; then echo "run make fmt; these files are not gofmt-clean:"; echo "$$out"; exit 1; fi

vet:
	$(GO) vet ./...

lint: build
	$(BIN) lint cases

check: fmt-check vet test lint table-check

clean:
	rm -rf bin dist

# The table pages under docs/ are generated from the committed results/ folders.
table: build
	$(BIN) table results --out .

table-check: build
	$(BIN) table results --out . --check

# Not part of check. e2e builds and runs the program on the jq cases; dist takes VERSION from the
# environment or the command line; vulncheck downloads govulncheck, so it needs the network.
GOVULNCHECK_VERSION = v1.10.0

e2e:
	sh scripts/e2e.sh

links:
	sh scripts/links.sh

dist:
	sh scripts/dist.sh

vulncheck:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@$(GOVULNCHECK_VERSION) ./...

# The demo in examples/demo, in a temporary directory (a few seconds once Go has its build cache).
# demo-check fails when its output differs from examples/demo/transcript.txt; CI runs it.
demo:
	bash examples/demo/run.sh

demo-check:
	sh scripts/demo-check.sh
