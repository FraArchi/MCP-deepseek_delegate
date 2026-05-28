# DeepSeek CLI Brief

## API Identity
- Domain: chat.deepseek.com (Web Interface)
- Users: Students, hobbyists, developers looking for free high-quality reasoning.
- Data profile: Text-heavy chat conversations, JSON-based message history, session tokens.

## Reachability Risk
- **High**. DeepSeek uses aggressive anti-bot protection including Cloudflare and a custom WebAssembly-based Proof of Work (PoW) challenge. Automated sniffing is likely to hit blocks without manual HAR or stealth browser sessions.

## Top Workflows
1. **Interactive Chat**: Sending prompts to DeepSeek-V3 or R1 models.
2. **DeepThink Reasoning**: Toggling the reasoning mode for complex logic/math.
3. **Conversation Management**: Listing, renaming, and deleting chat history.
4. **Knowledge Retrieval**: Toggling web search integration for real-time info.
5. **Session Export**: Exporting chat logs for local analysis or archival.

## Table Stakes
- Model selection (V3, R1, Flash).
- Streaming responses (likely SSE or WebSockets).
- Markdown rendering of output.
- Session persistence via token/cookie.

## Data Layer
- Primary entities: Conversations, Messages, Models, Sessions.
- Sync cursor: Conversation ID / Message timestamp.
- FTS/search: SQLite FTS5 for offline conversation search.

## Codebase Intelligence
- **Source**: xtekky/deepseek4free, CJackHwang/ds2api.
- **Auth**: JWT `userToken` extracted from browser `localStorage`.
- **Data model**: Messages grouped by conversation ID; `parent_message_id` for branching history.
- **PoW**: WebAssembly challenge solver required for automated requests.

## User Vision
- "Build from chat.deepseek.com then with reverse engineering create the APIs like it was deepseek's official API but from the web version."
- "Protezioni Anti-Bot: I siti di IA hanno spesso protezioni aggressive. Se il sistema non riesce a catturare endpoint utili, le fonti consigliano di utilizzare un export HAR manuale."

## Product Thesis
- Name: DeepSeek GOAT (DeepSeek Web-CLI)
- Why it should exist: Provides the power of DeepSeek's web reasoning (V3/R1) with the workflow speed of a CLI, adding offline search and local persistence that the web UI lacks.

## Build Priorities
1. **Local SQLite Sync**: Sync entire chat history for offline search.
2. **"DeepThink" CLI Mode**: First-class support for reasoning-heavy workflows.
3. **Transparent Proxy**: ds2api-style OpenAI-compatible local server.
4. **Session Management**: Easy login/logout and token handling.
