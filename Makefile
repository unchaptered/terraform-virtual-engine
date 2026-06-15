.DEFAULT_GOAL := help

BIN ?= ./tve
CMD ?= ./cmd/tve
DEMO_DIR ?= test/terraform/aws-vpc-basic
DEMO_OUT ?= ./.tve/demo/resources.json
SELECTED_DEMO_FILE ?= ./.tve/selected-demo-dir
DASHBOARD_ADDR ?= 127.0.0.1:8174

.PHONY: help dashboard build test demo parse export watch-build clean

help:
	@echo "Usage: make <command> [VARIABLE=value ...]"
	@echo ""
	@echo "Essential commands:"
	@echo "  dashboard  Build, choose a Terraform test dir, and run Web dashboard"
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
	@echo "  DEMO_DIR       Terraform example dir (default: $(DEMO_DIR); skips chooser when overridden)"
	@echo "  DEMO_OUT       Demo resources JSON path (default: $(DEMO_OUT))"
	@echo "  SELECTED_DEMO_FILE Last interactive Terraform dir selection (default: $(SELECTED_DEMO_FILE))"
	@echo "  DASHBOARD_ADDR Dashboard bind address (default: $(DASHBOARD_ADDR))"

dashboard: build
	@prompt="true"; \
	if [ "$(origin DEMO_DIR)" = "command line" ] || [ "$(origin DEMO_DIR)" = "environment" ]; then \
		prompt="false"; \
	fi; \
	demo_dir="$$(scripts/select-demo-dir.sh "$(DEMO_DIR)" "$$prompt" "test/terraform")"; \
	mkdir -p "$$(dirname "$(SELECTED_DEMO_FILE)")"; \
	printf "%s\n" "$$demo_dir" > "$(SELECTED_DEMO_FILE)"; \
	echo "Dashboard Terraform dir: $$demo_dir"; \
	"$(BIN)" dashboard "$$demo_dir" --out "$(DEMO_OUT)" --addr "$(DASHBOARD_ADDR)"

build:
	@go build -o "$(BIN)" "$(CMD)"
	@echo "Built $(BIN)"
	@if [ -t 0 ] && [ "$(filter build,$(MAKECMDGOALS))" = "build" ]; then \
		demo_dir="$$(scripts/select-demo-dir.sh "$(DEMO_DIR)" "true" "test/terraform")"; \
		mkdir -p "$$(dirname "$(SELECTED_DEMO_FILE)")"; \
		printf "%s\n" "$$demo_dir" > "$(SELECTED_DEMO_FILE)"; \
		echo "Selected Terraform dir: $$demo_dir"; \
		printf "Watch file changes and rebuild automatically? [Y/n] "; \
		read -r answer; \
		case "$$answer" in \
			n|N|no|NO) echo "Build watcher skipped" ;; \
			*) $(MAKE) watch-build ;; \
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
	@python3 scripts/watch-build.py "$(BIN)" "$(CMD)" "$(DEMO_DIR)" "$(SELECTED_DEMO_FILE)"

clean:
	@rm -f "$(BIN)"
	@rm -rf ./.tve
	@echo "Cleaned local build/demo artifacts"
