GO ?= go
GOFLAGS ?= -trimpath
LDFLAGS ?= -s -w

ifeq ($(OS),Windows_NT)
OUTPUT := bin/classeviva.exe
else
OUTPUT := bin/classeviva
endif

export CGO_ENABLED := 0

.PHONY: build install-local-mcp install-local-plugin install-claude

build:
	$(GO) build $(GOFLAGS) -ldflags '$(LDFLAGS)' -o "$(OUTPUT)" ./cmd/classeviva

# Register the local MCP server in the Codex user config so every local
# Codex task can start it with an absolute path, independent of the task's
# working folder. (Codex only; other agents use the committed config files
# or `make install-claude`.)
install-local-mcp: build
	@codex mcp remove classeviva --json >/dev/null 2>&1 || true
	codex mcp add classeviva -- "$(CURDIR)/$(OUTPUT)"

# Refresh the local Codex plugin and MCP registration from this checkout.
# (Codex only; Claude Code users can use `make install-claude` or the
# committed .mcp.json/.claude-plugin manifest.)
install-local-plugin: build
	@codex plugin remove classeviva@personal --json >/dev/null 2>&1 || true
	@codex plugin remove classeviva@classeviva-repo --json >/dev/null 2>&1 || true
	@codex plugin marketplace remove classeviva-repo --json >/dev/null 2>&1 || true
	codex plugin marketplace add "$(CURDIR)" --json
	codex plugin add classeviva@classeviva-repo --json
	@codex mcp remove classeviva --json >/dev/null 2>&1 || true
	codex mcp add classeviva -- "$(CURDIR)/$(OUTPUT)"

# Register the local MCP server in the Claude Code user config with an
# absolute path, so it is available from any working directory. Requires
# the `claude` CLI on PATH.
install-claude: build
	@claude mcp remove --scope user classeviva >/dev/null 2>&1 || true
	claude mcp add --scope user classeviva -- "$(CURDIR)/$(OUTPUT)"
