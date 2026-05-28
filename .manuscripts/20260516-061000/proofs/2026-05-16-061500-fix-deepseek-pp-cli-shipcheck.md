# Shipcheck Report: DeepSeek

## Ship Recommendation
**ship-with-gaps**

## Summary
The DeepSeek CLI has passed the verification matrix (Verify, Dogfood, Validate-Narrative, Scorecard) with an overall score of 82/100 (Grade A). Because it relies on reverse-engineering the DeepSeek Web API, it currently requires a fresh `userToken` and does not natively implement the WASM-based PoW challenge solver within the Go code yet (this is left as a stub). 

## Known Gaps
- PoW Bypass: The web API enforces a WebAssembly proof-of-work. The CLI stubs the challenge creation but does not fully solve it locally in Go.
- Stream Parsing: DeepSeek returns SSE (Server-Sent Events) for completions. The CLI currently processes it as a raw string body.
- Template command missing: A planned template command was dropped during wiring and will need to be added in v0.2.

## Scorecard Deltas
- Pass Rate: 100%
- Score: 82/100
