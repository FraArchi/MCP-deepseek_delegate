package agent

import (
	"testing"
)

func TestStripMarkdown(t *testing.T) {
	tests := []struct {
		name     string
		input    string
		expected string
	}{
		{
			name:     "no markdown",
			input:    "hello world",
			expected: "hello world",
		},
		{
			name:     "code block with json",
			input:    "```json\n{\"foo\": \"bar\"}\n```",
			expected: "{\"foo\": \"bar\"}",
		},
		{
			name:     "code block without language",
			input:    "```\n{\"foo\": \"bar\"}\n```",
			expected: "{\"foo\": \"bar\"}",
		},
		{
			name:     "single backticks",
			input:    "`hello`",
			expected: "hello",
		},
		{
			name:     "code block single line",
			input:    "```foo```",
			expected: "foo",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actual := stripMarkdown(tt.input)
			if actual != tt.expected {
				t.Errorf("stripMarkdown(%q) = %q; expected %q", tt.input, actual, tt.expected)
			}
		})
	}
}

func TestExtractJSON(t *testing.T) {
	tests := []struct {
		name         string
		input        string
		expectedJSON string
		expectedRest string
	}{
		{
			name:         "simple object",
			input:        "{\"foo\": \"bar\"}",
			expectedJSON: "{\"foo\": \"bar\"}",
			expectedRest: "",
		},
		{
			name:         "object with trailing text",
			input:        "{\"foo\": \"bar\"}\nAnd some text.",
			expectedJSON: "{\"foo\": \"bar\"}",
			expectedRest: "\nAnd some text.",
		},
		{
			name:         "nested objects and strings with escaped quotes",
			input:        "{\"foo\": \"bar \\\"nested\\\"\", \"nested\": {\"key\": 42}} remainder",
			expectedJSON: "{\"foo\": \"bar \\\"nested\\\"\", \"nested\": {\"key\": 42}}",
			expectedRest: " remainder",
		},
		{
			name:         "array",
			input:        "[1, 2, 3] trailing",
			expectedJSON: "[1, 2, 3]",
			expectedRest: " trailing",
		},
		{
			name:         "no json at all",
			input:        "just some plain text",
			expectedJSON: "just some plain text",
			expectedRest: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actualJSON, actualRest := extractJSON(tt.input)
			if actualJSON != tt.expectedJSON || actualRest != tt.expectedRest {
				t.Errorf("extractJSON(%q) = (%q, %q); expected (%q, %q)",
					tt.input, actualJSON, actualRest, tt.expectedJSON, tt.expectedRest)
			}
		})
	}
}

func TestParseAction(t *testing.T) {
	tests := []struct {
		name             string
		input            string
		expectedType     string
		expectedTarget   string
		expectedJsonArgs string
	}{
		{
			name:             "finished simple",
			input:            "FINISHED: Hello world",
			expectedType:     "FINISHED",
			expectedTarget:   "Hello world",
			expectedJsonArgs: "",
		},
		{
			name:             "finished with think block",
			input:            "<think>Analyzing...</think>\nFINISHED: Completed successfully",
			expectedType:     "FINISHED",
			expectedTarget:   "Completed successfully",
			expectedJsonArgs: "",
		},
		{
			name:             "execute simple",
			input:            "EXECUTE: run_shell_command {\"command\": \"ls\"}",
			expectedType:     "EXECUTE",
			expectedTarget:   "run_shell_command",
			expectedJsonArgs: "{\"command\": \"ls\"}",
		},
		{
			name:             "execute multi-line json",
			input:            "EXECUTE: write_file {\n  \"path\": \"test.txt\",\n  \"content\": \"hello\"\n}",
			expectedType:     "EXECUTE",
			expectedTarget:   "write_file",
			expectedJsonArgs: "{\n  \"path\": \"test.txt\",\n  \"content\": \"hello\"\n}",
		},
		{
			name:             "execute with markdown block",
			input:            "EXECUTE: write_file\n```json\n{\n  \"path\": \"test.txt\",\n  \"content\": \"hello\"\n}\n```",
			expectedType:     "EXECUTE",
			expectedTarget:   "write_file",
			expectedJsonArgs: "{\n  \"path\": \"test.txt\",\n  \"content\": \"hello\"\n}",
		},
		{
			name:             "execute with trailing fluff",
			input:            "EXECUTE: run_shell_command {\"command\": \"echo test\"}\nI hope this command helps in completing the task.",
			expectedType:     "EXECUTE",
			expectedTarget:   "run_shell_command",
			expectedJsonArgs: "{\"command\": \"echo test\"}",
		},
		{
			name:             "execute no args",
			input:            "EXECUTE: get_env",
			expectedType:     "EXECUTE",
			expectedTarget:   "get_env",
			expectedJsonArgs: "{}",
		},
		{
			name:             "unknown format",
			input:            "I don't know what to do next",
			expectedType:     "UNKNOWN",
			expectedTarget:   "",
			expectedJsonArgs: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			actType, target, jsonArgs := parseAction(tt.input)
			if actType != tt.expectedType || target != tt.expectedTarget || jsonArgs != tt.expectedJsonArgs {
				t.Errorf("parseAction(%q) = (%q, %q, %q); expected (%q, %q, %q)",
					tt.input, actType, target, jsonArgs, tt.expectedType, tt.expectedTarget, tt.expectedJsonArgs)
			}
		})
	}
}
