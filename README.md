# DeepSeek Web CLI

**The full power of DeepSeek V3/R1 reasoning from the web interface, wrapped in a scriptable CLI.**

Bypass the limits of the official API by driving the chat.deepseek.com web interface directly. Features a built-in PoW solver, offline chat history search, and a transparent OpenAI-compatible proxy.

Learn more at [DeepSeek Web](https://chat.deepseek.com).

Printed by [@FraArchi](https://github.com/FraArchi) (FraArchi).

## Install

The recommended path installs both the `deepseek-pp-cli` binary and the `pp-deepseek` agent skill (Claude Code, Codex, Cursor, Gemini CLI, GitHub Copilot, and other agents supported by the upstream [`skills`](https://github.com/vercel-labs/skills) CLI) in one shot:

```bash
npx -y @mvanhorn/printing-press install deepseek
```

For CLI only (no skill):

```bash
npx -y @mvanhorn/printing-press install deepseek --cli-only
```

For skill only — installs the skill into the same agents as the default command above, but skips the CLI binary (use this to update or reinstall just the skill):

```bash
npx -y @mvanhorn/printing-press install deepseek --skill-only
```

To constrain the skill install to one or more specific agents (repeatable — agent names match the [`skills`](https://github.com/vercel-labs/skills) CLI):

```bash
npx -y @mvanhorn/printing-press install deepseek --agent claude-code
npx -y @mvanhorn/printing-press install deepseek --agent claude-code --agent codex
```

### Without Node

The generated install path is category-agnostic until this CLI is published. If `npx` is not available before publish, install Node or use the category-specific Go fallback from the public-library entry after publish.

### Pre-built binary

Download a pre-built binary for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/deepseek-current). On macOS, clear the Gatekeeper quarantine: `xattr -d com.apple.quarantine <binary>`. On Unix, mark it executable: `chmod +x <binary>`.

<!-- pp-hermes-install-anchor -->
## Install for Hermes

From the Hermes CLI:

```bash
hermes skills install mvanhorn/printing-press-library/cli-skills/pp-deepseek --force
```

Inside a Hermes chat session:

```bash
/skills install mvanhorn/printing-press-library/cli-skills/pp-deepseek --force
```

## Install for OpenClaw

Tell your OpenClaw agent (copy this):

```
Install the pp-deepseek skill from https://github.com/mvanhorn/printing-press-library/tree/main/cli-skills/pp-deepseek. The skill defines how its required CLI can be installed.
```

## Use with Claude Desktop

This CLI ships an [MCPB](https://github.com/modelcontextprotocol/mcpb) bundle — Claude Desktop's standard format for one-click MCP extension installs (no JSON config required).

To install:

1. Download the `.mcpb` for your platform from the [latest release](https://github.com/mvanhorn/printing-press-library/releases/tag/deepseek-current).
2. Double-click the `.mcpb` file. Claude Desktop opens and walks you through the install.
3. Fill in `DEEPSEEK_USER_TOKEN` when Claude Desktop prompts you.

Requires Claude Desktop 1.0.0 or later. Pre-built bundles ship for macOS Apple Silicon (`darwin-arm64`) and Windows (`amd64`, `arm64`); for other platforms, use the manual config below.

<details>
<summary>Manual JSON config (advanced)</summary>

If you can't use the MCPB bundle (older Claude Desktop, unsupported platform), install the MCP binary and configure it manually.


Install the MCP binary from this CLI's published public-library entry or pre-built release.

Add to your Claude Desktop config (`~/Library/Application Support/Claude/claude_desktop_config.json`):

```json
{
  "mcpServers": {
    "deepseek": {
      "command": "deepseek-pp-mcp",
      "env": {
        "DEEPSEEK_USER_TOKEN": "<your-key>"
      }
    }
  }
}
```

</details>

## Authentication

Requires a userToken extracted from the browser's localStorage after logging into chat.deepseek.com.

## Quick Start

```bash
# Ask a complex question using DeepSeek-R1 reasoning
deepseek-pp-cli chat create-completion --prompt "Write a python script" --thinking-enabled true

```

## Unique Features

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

## Usage

Run `deepseek-pp-cli --help` for the full command reference and flag list.

## Commands

### chat

Operations on completion

- **`deepseek-pp-cli chat create-completion`** - POST /api/v0/chat/completion
- **`deepseek-pp-cli chat create-create-pow-challenge`** - POST /api/v0/chat/create_pow_challenge

### chat_session

Operations on create

- **`deepseek-pp-cli chat_session`** - POST /api/v0/chat_session/create

### settings_client

Operations on settings

- **`deepseek-pp-cli settings_client`** - GET /api/v0/client/settings


## Output Formats

```bash
# Human-readable table (default in terminal, JSON when piped)
deepseek-pp-cli chat create-completion --chat-session-id 550e8400-e29b-41d4-a716-446655440000

# JSON for scripting and agents
deepseek-pp-cli chat create-completion --chat-session-id 550e8400-e29b-41d4-a716-446655440000 --json

# Filter to specific fields
deepseek-pp-cli chat create-completion --chat-session-id 550e8400-e29b-41d4-a716-446655440000 --json --select id,name,status

# Dry run — show the request without sending
deepseek-pp-cli chat create-completion --chat-session-id 550e8400-e29b-41d4-a716-446655440000 --dry-run

# Agent mode — JSON + compact + no prompts in one flag
deepseek-pp-cli chat create-completion --chat-session-id 550e8400-e29b-41d4-a716-446655440000 --agent
```

## Agent Usage

This CLI is designed for AI agent consumption:

- **Non-interactive** - never prompts, every input is a flag
- **Pipeable** - `--json` output to stdout, errors to stderr
- **Filterable** - `--select id,name` returns only fields you need
- **Previewable** - `--dry-run` shows the request without sending
- **Explicit retries** - add `--idempotent` to create retries when a no-op success is acceptable
- **Confirmable** - `--yes` for explicit confirmation of destructive actions
- **Piped input** - write commands can accept structured input when their help lists `--stdin`
- **Offline-friendly** - sync/search commands can use the local SQLite store when available
- **Agent-safe by default** - no colors or formatting unless `--human-friendly` is set

Exit codes: `0` success, `2` usage error, `3` not found, `4` auth error, `5` API error, `7` rate limited, `10` config error.

## Health Check

```bash
deepseek-pp-cli doctor
```

Verifies configuration, credentials, and connectivity to the API.

## Configuration

Config file: `~/.config/deepseek-pp-cli/config.toml`

Static request headers can be configured under `headers`; per-command header overrides take precedence.

Environment variables:

| Name | Kind | Required | Description |
| --- | --- | --- | --- |
| `DEEPSEEK_USER_TOKEN` | per_call | Yes | Set to your API credential. |

## Troubleshooting
**Authentication errors (exit code 4)**
- Run `deepseek-pp-cli doctor` to check credentials
- Verify the environment variable is set: `echo $DEEPSEEK_USER_TOKEN`
**Not found errors (exit code 3)**
- Check the resource ID is correct
- Run the `list` command to see available items

### API-specific

- **403 Forbidden or PoW failure** — Ensure your userToken is fresh and the built-in solver is active.

## HTTP Transport

This CLI uses Chrome-compatible HTTP transport for browser-facing endpoints. It does not require a resident browser process for normal API calls.

## Discovery Signals

This CLI was generated with browser-captured traffic analysis.
- Target observed: https://chat.deepseek.com/
- Capture coverage: 1 API entries from 1 total network entries
- Reachability: browser_clearance_http (90% confidence)
- Generation hints: requires_protected_client

---

## Sources & Inspiration

This CLI was built by studying these projects and resources:

- [**deepseek4free**](https://github.com/xtekky/deepseek4free) — Python
- [**ds2api**](https://github.com/CJackHwang/ds2api) — Go
- [**DeeperSeek**](https://github.com/theAbdoSabbagh/DeeperSeek) — Python

Generated by [CLI Printing Press](https://github.com/mvanhorn/cli-printing-press)
