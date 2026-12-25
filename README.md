# ✦ SALAMEY FORGE

**An AI coding agent in your terminal — built on charm.land.**
BubbleTea v2 TUI cockpit + deterministic repo scanner + streaming LLM chat with real tools.

Not a reskin: a ground-up rebuild of the Salamey/Crush concept — smaller, faster, honest.

## Features

- **TUI Cockpit** (BubbleTea v2 + Lipgloss): workspace dashboard with health gauge, languages, largest files, duplicates, navigable findings (`j/k`)
- **AI Chat** (`c`): streaming tokens from any provider, press `a` to auto-ask the agent about scan findings
- **Multi-Provider**: OpenAI, Anthropic, OpenRouter, xAI, DeepSeek, **Ollama & LM Studio (local, no key)**, or any OpenAI-compatible endpoint via `SALAMEY_BASE_URL`
- **Real Tools**: `read_file`, `list_dir`, `grep` — plus `write_file` & `run_shell` gated behind in-TUI approval (`y` = go). Project-sandboxed paths.
- **Deterministic Scanner**: TODO/FIXME/HACK, credential heuristics, oversized files, SHA-256 duplicates, git stats, Health 0–100
- **Export** (`e`): `REPORT.md` + `report.json` + `report.html`
- **Sessions**: transcript saved to `.salamey/last-session.md`
- **CLI**: `scan`, `scan --json`, `models`, `version` — CI-friendly exit codes

## Quickstart

```bash
go build -o salamey-forge .
export OPENAI_API_KEY=sk-...        # or ANTHROPIC_API_KEY / OPENROUTER_API_KEY / XAI_API_KEY / DEEPSEEK_API_KEY
# local & free: ollama pull llama3.1   (no key needed)
./salamey-forge .                    # TUI: c = chat, m = models, ? = help, q = quit
./salamey-forge scan . --json        # headless scanner for CI
./salamey-forge models               # provider + key status
```

Custom endpoint (vLLM, Groq, Together, LM Studio…):

```bash
SALAMEY_BASE_URL=http://localhost:1234/v1 SALAMEY_MODEL=... SALAMEY_API_KEY=... ./salamey-forge
SALAMEY_PROVIDER=Anthropic SALAMEY_MODEL=claude-sonnet-4-5 ./salamey-forge
```

## Keys

| Context | Keys |
|---|---|
| Dashboard | `c` chat · `a` ask-AI-findings · `m` models · `r` rescan · `e` export · `j/k` · `?` help · `q` quit |
| Chat | `enter` send · `esc` dashboard · `ctrl+u` clear · `ctrl+c` quit |
| Models | `j/k` choose · `enter` activate |
| Tool approval | `y` approve · any other key reject |

## Build

```bash
go vet ./... && go test ./... && go build -o salamey-forge .
```

## License

MIT

## SALAMEY VM + Planner (v0.3)

- **Own stack VM** (`vm.go`): assembler → bytecode, 1K stack, 64 KiB memory, 8 registers, flags, CALL/RET, syscalls PRINT/READFILE/SCAN/SHELL, step-limit + bounds checks. Try: `./salamey-forge vm run examples/fib.svm .`
- **Planner** (`planner.go`): DeepMind-style beam search over fix-action sequences (value/cost/risk world-model heuristic, deterministic). `./salamey-forge plan .`
- **MCP server** (`mcp/`): stdio JSON-RPC, 11 tools incl. `salamey_vm_run`, `salamey_plan`, `salamey_run_tests`. Register in opencode.jsonc under `mcp.servers.salamey-forge` with command `["/path/to/salamey-mcp"]` (keep `salamey-forge` binary next to it).
