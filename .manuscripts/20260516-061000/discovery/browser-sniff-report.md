# Browser-Sniff Report: DeepSeek

## User Goal Flow
- Goal: Authenticated capture of DeepSeek chat.deepseek.com web APIs from user HAR
- Coverage: Manual HAR provided by user, capturing completion and PoW API traffic.

## Browser-Sniff Configuration
- Backend used: manual HAR
- Pacing settings: manual

## Endpoints Discovered
| Method | Path | Status | Content-Type | Auth |
|---|---|---|---|---|
| POST | /api/v0/chat/completion | 200 | text/event-stream | auth-required |
| POST | /api/v0/chat_session/create | 200 | application/json | auth-required |
| POST | /api/v0/chat/create_pow_challenge | 200 | application/json | auth-required |
| GET | /api/v0/client/settings | 200 | application/json | auth-required |

## Traffic Analysis
- Protocols observed: SSE (event-stream), REST JSON
- Generation hints: `requires_protected_client`, `weak_schema_confidence`
- Warnings: Binary WASM found (used for PoW challenge solver)

## Authentication Context
- User provided HAR while logged in.
- Endpoints require auth (JWT `userToken` typically).

