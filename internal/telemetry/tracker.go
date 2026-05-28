package telemetry

import "sync/atomic"

var (
	TotalBrainInputTokens  int64
	TotalBrainOutputTokens int64
	TotalToolCalls         int64
)

func TrackBrainUsage(input string, output string) {
	atomic.AddInt64(&TotalBrainInputTokens, int64(len(input)/4))
	atomic.AddInt64(&TotalBrainOutputTokens, int64(len(output)/4))
	atomic.AddInt64(&TotalToolCalls, 1)
}
