.DEFAULT_GOAL := help

BIN ?= ./tve
CMD ?= ./cmd/tve
DEMO_DIR ?= test/terraform/aws-vpc-basic
DEMO_OUT ?= ./.tve/demo/resources.json
DASHBOARD_ADDR ?= 127.0.0.1:8174

.PHONY: help dashboard build test demo parse export watch-build clean

help:
	@echo "Usage: make <command> [VARIABLE=value ...]"
	@echo ""
	@echo "Essential commands:"
	@echo "  dashboard  Build and run Web dashboard for DEMO_DIR"
	@echo "  build      Build CLI binary to $(BIN)"
	@echo "  test       Run Go tests"
	@echo ""
	@echo "Helper commands:"
	@echo "  demo       Build, export demo JSON, and show parsed resources"
	@echo "  parse      Build and parse DEMO_DIR to stdout"
	@echo "  export     Build and export DEMO_DIR resources JSON to DEMO_OUT"
	@echo "  clean      Remove local build/demo artifacts"
	@echo "  help       Show this help message"
	@echo ""
	@echo "Advanced commands:"
	@echo "  watch-build Watch Go source files and rebuild $(BIN) on change"
	@echo ""
	@echo "Variables:"
	@echo "  BIN            CLI binary path (default: $(BIN))"
	@echo "  DEMO_DIR       Terraform example dir (default: $(DEMO_DIR))"
	@echo "  DEMO_OUT       Demo resources JSON path (default: $(DEMO_OUT))"
	@echo "  DASHBOARD_ADDR Dashboard bind address (default: $(DASHBOARD_ADDR))"

dashboard: build
	@"$(BIN)" dashboard "$(DEMO_DIR)" --out "$(DEMO_OUT)" --addr "$(DASHBOARD_ADDR)"

build:
	@go build -o "$(BIN)" "$(CMD)"
	@echo "Built $(BIN)"
	@if [ -t 0 ]; then \
		printf "Watch file changes and rebuild automatically? [y/N] "; \
		read -r answer; \
		case "$$answer" in \
			y|Y|yes|YES) $(MAKE) watch-build ;; \
			*) echo "Build watcher skipped" ;; \
		esac; \
	fi

test:
	@go test ./...

demo: build
	@"$(BIN)" export "$(DEMO_DIR)" --out "$(DEMO_OUT)"
	@"$(BIN)" parse "$(DEMO_DIR)"

parse: build
	@"$(BIN)" parse "$(DEMO_DIR)"

export: build
	@"$(BIN)" export "$(DEMO_DIR)" --out "$(DEMO_OUT)"

watch-build:
	@python3 scripts/watch-build.py "$(BIN)" "$(CMD)"

clean:
	@rm -f "$(BIN)"
	@rm -rf ./.tve
	@echo "Cleaned local build/demo artifacts"
