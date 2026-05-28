# DeepSeek CLI Absorb Manifest

## Absorb Manifest

### Absorbed (match or beat everything that exists)
| # | Feature | Best Source | Our Implementation | Added Value |
|---|---------|-----------|-------------------|-------------|
| 1 | Send Prompt (DeepThink) | deepseek4free | `chat completion --prompt --deepthink` | Agent-friendly output, --json, session continuity |
| 2 | Model Selection | deepseek4free | `chat completion --model` | Typed flags, validation |
| 3 | Session Management | deepseek4free | `chat-session create` | Local SQLite caching of sessions |
| 4 | Web Search Toggle | DeeperSeek | `chat completion --search` | Explicit toggle |
| 5 | PoW Bypass | deepseek4free | `chat create-pow-challenge` | Transparent solver built into transport |

### Transcendence (only possible with our approach)
| # | Feature | Command | Buildability | Why Only We Can Do This |
|---|---------|---------|--------------|------------------------|
| 1 | Offline Chat History Search | `chat-session search` | hand-code | SQLite FTS5 index of all past interactions |
| 2 | Prompt Templating | `chat completion --template` | hand-code | Local store of reusable system prompts |
| 3 | Transparent Proxy | `proxy start` | hand-code | Runs a local OpenAI-compatible endpoint bridging to the web API |

