package chat

import (
	"testing"
	"time"

	"github.com/jjmrocha/ai-toolkit/agent"
	"github.com/jjmrocha/ai-toolkit/llm"
	"github.com/stretchr/testify/assert"
)

func TestDefaultTelemetryFormatter(t *testing.T) {
	tests := []struct {
		name     string
		meta     agent.Metadata
		expected string
	}{
		{
			name:     "empty metadata",
			meta:     agent.Metadata{},
			expected: "",
		},
		{
			name:     "tool calls only",
			meta:     agent.Metadata{ToolCalls: 3},
			expected: " 3 tool calls",
		},
		{
			name:     "a single tool call reads as one call",
			meta:     agent.Metadata{ToolCalls: 1},
			expected: " 1 tool call",
		},
		{
			name: "all fields",
			meta: agent.Metadata{
				ToolCalls:    2,
				LLMDuration:  1300 * time.Millisecond,
				ToolDuration: 500 * time.Millisecond,
				Stats: llm.Stats{
					PromptTokens: 1200,
					OutputTokens: 412,
					TotalTokens:  1500,
				},
			},
			expected: " 2 tool calls · 1s llm · 500ms tools · ↑1.20K ↓412 tokens",
		},
		{
			name:     "input tokens only",
			meta:     agent.Metadata{Stats: llm.Stats{PromptTokens: 1200}},
			expected: " ↑1.20K tokens",
		},
		{
			name:     "cached share shown after the prompt tokens",
			meta:     agent.Metadata{Stats: llm.Stats{PromptTokens: 12300, CacheReadTokens: 9840, OutputTokens: 850}},
			expected: " ↑12.30K (80% cached) ↓850 tokens",
		},
		{
			name:     "cached share rounds down",
			meta:     agent.Metadata{Stats: llm.Stats{PromptTokens: 1000, CacheReadTokens: 999}},
			expected: " ↑1K (99% cached) tokens",
		},
		{
			name:     "cached share below one percent hidden",
			meta:     agent.Metadata{Stats: llm.Stats{PromptTokens: 1000, CacheReadTokens: 5}},
			expected: " ↑1K tokens",
		},
		{
			name:     "cached tokens without prompt tokens hidden",
			meta:     agent.Metadata{Stats: llm.Stats{CacheReadTokens: 50, OutputTokens: 10}},
			expected: " ↓10 tokens",
		},
		{
			name:     "reply truncated at anthropic's max_tokens is flagged",
			meta:     agent.Metadata{Stats: llm.Stats{OutputTokens: 100}, StopReason: "max_tokens"},
			expected: " ↓100 tokens · ⚠ truncated",
		},
		{
			name:     "reply truncated at openrouter's length is flagged",
			meta:     agent.Metadata{Stats: llm.Stats{OutputTokens: 100}, StopReason: "length"},
			expected: " ↓100 tokens · ⚠ truncated",
		},
		{
			name:     "normal stop reason not flagged",
			meta:     agent.Metadata{Stats: llm.Stats{OutputTokens: 100}, StopReason: "end_turn"},
			expected: " ↓100 tokens",
		},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			// given
			meta := tc.meta

			// when
			result := DefaultTelemetryFormatter(meta)

			// then
			assert.Equal(t, tc.expected, result)
		})
	}
}
