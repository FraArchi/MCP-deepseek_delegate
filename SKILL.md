---
name: pp-deepseek
description: "The full power of DeepSeek V3/R1 reasoning from the web interface, wrapped in a scriptable CLI. Trigger phrases: `ask deepseek`, `deepseek reasoning`, `search deepseek history`, `deepseek proxy`, `run deepseek`."
author: "FraArchi"
license: "Apache-2.0"
argument-hint: "<command> [args] | install cli|mcp"
allowed-tools: "Read Bash"
metadata:
  openclaw:
    requires:
      bins:
        - deepseek-pp-cli
---

# DeepSeek Web — Printing Press CLI

## Prerequisites: Install the CLI

This skill drives the `deepseek-pp-cli` binary. **You must verify the CLI is installed before invoking any command from this skill.** If it is missing, install it first:

1. Install via the Printing Press installer:
   ```bash
   npx -y @mvanhorn/printing-press install deepseek --cli-only
   ```
2. Verify: `deepseek-pp-cli --version`
3. Ensure `$GOPATH/bin` (or `$HOME/go/bin`) is on `$PATH`.

If the `npx` install fails before this CLI has a public-library category, install Node or use the category-specific Go fallback after publish.

If `--version` reports "command not found" after install, the install step did not put the binary on `$PATH`. Do not proceed with skill commands until verification succeeds.

Bypass the limits of the official API by driving the chat.deepseek.com web interface directly. Features a built-in PoW solver, offline chat history search, and a transparent OpenAI-compatible proxy.

## When to Use This CLI

Use this CLI when you need free access to DeepSeek's advanced reasoning models (R1/V3) for agent workflows, or want to index and search your past web conversations offline.

## Unique Capabilities

These capabilities aren't available in any other tool for this API.

### Local state that compounds
- **`chat-session search`** — Instantly search your entire DeepSeek chat history offline.

  _Agents can retrieve past reasoning without burning tokens on redundant API calls._

  ```bash
  deepseek-pp-cli chat-session search "proof of work" --json
  ```

### Agent-native plumbing
- **`proxy start`** — Run a local OpenAI-compatible server backed by the DeepSeek Web API.

  _Allows drop-in replacement of DeepSeek Web into any existing agent framework._

  ```bash
  deepseek-pp-cli proxy start --port 8080
  ```

## HTTP Transport

This CLI uses Chrome-compatible HTTP transport for browser-facing endpoints. It does not require a resident browser process for normal API calls.

## Discovery Signals

This CLI was generated with browser-observed traffic context.
- Capture coverage: 1 API entries from 1 total network entries
- Generation hints: requires_protected_client

## Command Reference

**chat** — Operations on completion

- `deepseek-pp-cli chat create-completion` — POST /api/v0/chat/completion
- `deepseek-pp-cli chat create-create-pow-challenge` — POST /api/v0/chat/create_pow_challenge

**chat_session** — Operations on create

- `deepseek-pp-cli chat_session` — POST /api/v0/chat_session/create

**settings_client** — Operations on settings

- `deepseek-pp-cli settings_client` — GET /api/v0/client/settings


### Finding the right command

When you know what you want to do but not which command does it, ask the CLI directly:

```bash
deepseek-pp-cli which "<capability in your own words>"
```

`which` resolves a natural-language capability query to the best matching command from this CLI's curated feature index. Exit code `0` means at least one match; exit code `2` means no confident match — fall back to `--help` or use a narrower query.

## Recipes


### Ask with DeepThink

```bash
deepseek-pp-cli chat create-completion --prompt "Explain quantum mechanics" --thinking-enabled true
```

Enable reasoning mode for complex queries.

### Search offline history

```bash
deepseek-pp-cli chat-session search "quantum"
```

Find past discussions instantly.

### Run Local Proxy

```bash
deepseek-pp-cli proxy start
```

Serve an OpenAI-compatible endpoint locally.

## Auth Setup

Requires a userToken extracted from the browser's localStorage after logging into chat.deepseek.com.

Run `deepseek-pp-cli doctor` to verify setup.

## Agent Mode

Add `--agent` to any command. Expands to: `--json --compact --no-input --no-color --yes`.

- **Pipeable** — JSON on stdout, errors on stderr
- **Filterable** — `--select` keeps a subset of fields. Dotted paths descend into nested structures; arrays traverse element-wise. Critical for keeping context small on verbose APIs:

  ```bash
  deepseek-pp-cli chat create-completion --chat-session-id 550e8400-e29b-41d4-a716-446655440000 --agent --select id,name,status
  ```
- **Previewable** — `--dry-run` shows the request without sending
- **Offline-friendly** — sync/search commands can use the local SQLite store when available
- **Non-interactive** — never prompts, every input is a flag
- **Explicit retries** — use `--idempotent` only when an already-existing create should count as success

### Response envelope

Commands that read from the local store or the API wrap output in a provenance envelope:

```json
{
  "meta": {"source": "live" | "local", "synced_at": "...", "reason": "..."},
  "results": <data>
}
```

Parse `.results` for data and `.meta.source` to know whether it's live or local. A human-readable `N results (live)` summary is printed to stderr only when stdout is a terminal AND no machine-format flag (`--json`, `--csv`, `--compact`, `--quiet`, `--plain`, `--select`) is set — piped/agent consumers and explicit-format runs get pure JSON on stdout.

## Agent Feedback

When you (or the agent) notice something off about this CLI, record it:

```
deepseek-pp-cli feedback "the --since flag is inclusive but docs say exclusive"
deepseek-pp-cli feedback --stdin < notes.txt
deepseek-pp-cli feedback list --json --limit 10
```

Entries are stored locally at `~/.deepseek-pp-cli/feedback.jsonl`. They are never POSTed unless `DEEPSEEK_FEEDBACK_ENDPOINT` is set AND either `--send` is passed or `DEEPSEEK_FEEDBACK_AUTO_SEND=true`. Default behavior is local-only.

Write what *surprised* you, not a bug report. Short, specific, one line: that is the part that compounds.

## Output Delivery

Every command accepts `--deliver <sink>`. The output goes to the named sink in addition to (or instead of) stdout, so agents can route command results without hand-piping. Three sinks are supported:

| Sink | Effect |
|------|--------|
| `stdout` | Default; write to stdout only |
| `file:<path>` | Atomically write output to `<path>` (tmp + rename) |
| `webhook:<url>` | POST the output body to the URL (`application/json` or `application/x-ndjson` when `--compact`) |

Unknown schemes are refused with a structured error naming the supported set. Webhook failures return non-zero and log the URL + HTTP status on stderr.

## Named Profiles

A profile is a saved set of flag values, reused across invocations. Use it when a scheduled agent calls the same command every run with the same configuration - HeyGen's "Beacon" pattern.

```
deepseek-pp-cli profile save briefing --json
deepseek-pp-cli --profile briefing chat create-completion --chat-session-id 550e8400-e29b-41d4-a716-446655440000
deepseek-pp-cli profile list --json
deepseek-pp-cli profile show briefing
deepseek-pp-cli profile delete briefing --yes
```

Explicit flags always win over profile values; profile values win over defaults. `agent-context` lists all available profiles under `available_profiles` so introspecting agents discover them at runtime.

## Exit Codes

| Code | Meaning |
|------|---------|
| 0 | Success |
| 2 | Usage error (wrong arguments) |
| 3 | Resource not found |
| 4 | Authentication required |
| 5 | API error (upstream issue) |
| 7 | Rate limited (wait and retry) |
| 10 | Config error |

## Argument Parsing

Parse `$ARGUMENTS`:

1. **Empty, `help`, or `--help`** → show `deepseek-pp-cli --help` output
2. **Starts with `install`** → ends with `mcp` → MCP installation; otherwise → see Prerequisites above
3. **Anything else** → Direct Use (execute as CLI command with `--agent`)

## MCP Server Installation

Install the MCP binary from this CLI's published public-library entry or pre-built release, then register it:

```bash
claude mcp add deepseek-pp-mcp -- deepseek-pp-mcp
```

Verify: `claude mcp list`

## Direct Use

1. Check if installed: `which deepseek-pp-cli`
   If not found, offer to install (see Prerequisites at the top of this skill).
2. Match the user query to the best command from the Unique Capabilities and Command Reference above.
3. Execute with the `--agent` flag:
   ```bash
   deepseek-pp-cli <command> [subcommand] [args] --agent
   ```
4. If ambiguous, drill into subcommand help: `deepseek-pp-cli <command> --help`.
