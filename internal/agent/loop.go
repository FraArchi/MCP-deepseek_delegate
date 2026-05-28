package agent

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"os"
	"strings"
	"time"

	"deepseek-pp-cli/internal/apiaggregator"
	"deepseek-pp-cli/internal/client"
	"deepseek-pp-cli/internal/system"
	"deepseek-pp-cli/internal/telemetry"
)

type AgentLoop struct {
	MaxIterations int
	Timeout       time.Duration
	Client        *client.Client
	SessionID     string
	ParentMsgID   int64
}

func NewLoop(c *client.Client, maxSteps int, timeout time.Duration) *AgentLoop {
	return &AgentLoop{
		MaxIterations: maxSteps,
		Timeout:       timeout,
		Client:        c,
	}
}

func (l *AgentLoop) Run(ctx context.Context, goal string) (string, error) {
	// 1. Create Session
	session, err := l.Client.CreateSession()
	if err != nil {
		return "", fmt.Errorf("creating agent session: %v", err)
	}
	l.SessionID = session
	log.Printf("[Agent] Starting loop with Session ID: %s", l.SessionID)

	// 2. Initial Prompt
	currentPrompt := fmt.Sprintf("AGENT_GOAL: %s\nPROTOCOL: Output ONLY commands in format: EXECUTE: [TOOL] [JSON_ARGS]. Tools: run_shell_command, read_file, write_file, list_directory, glob, replace, grep_search, web_fetch, google_web_search, http_request, apply_patch, sleep, kill_process, get_env. If done, output: FINISHED: [RESPONSE]. BE TERSE.", goal)

	for i := 0; i < l.MaxIterations; i++ {
		log.Printf("[Agent] Iteration %d/%d", i+1, l.MaxIterations)
		
		// Call DeepSeek
		resp, err := l.callBrain(ctx, currentPrompt)
		if err != nil {
			return "", err
		}

		// Update State
		l.ParentMsgID = resp.MessageID
		content := resp.Content

		// Robust Parsing
		actionType, target, jsonArgs := parseAction(content)

		if actionType == "FINISHED" {
			return target, nil
		}

		if actionType == "EXECUTE" {
			toolResult, err := l.executeTool(ctx, target, jsonArgs)
			if err != nil {
				errorReport, _ := json.Marshal(map[string]any{
					"tool":          target,
					"args":          jsonArgs,
					"error":         err.Error(),
					"stdout_stderr": toolResult,
				})
				currentPrompt = fmt.Sprintf("TOOL_ERROR: %s", string(errorReport))
			} else {
				currentPrompt = fmt.Sprintf("TOOL_OUTPUT: %s", toolResult)
			}
			continue
		}

		if actionType == "UNKNOWN" {
			currentPrompt = "TOOL_ERROR: Invalid response format. You MUST respond with either 'EXECUTE: [toolName] [JSON_args]' or 'FINISHED: [final_response]'."
			continue
		}
	}

	return "", fmt.Errorf("reached max iterations (%d)", l.MaxIterations)
}

func (l *AgentLoop) callBrain(ctx context.Context, prompt string) (*apiaggregator.AggregatedResponse, error) {
	payload := map[string]any{
		"chat_session_id":  l.SessionID,
		"prompt":           prompt,
		"model_type":       "expert",
		"thinking_enabled": true,
		"search_enabled":   true,
		"ref_file_ids":     []string{},
	}
	if l.ParentMsgID != 0 {
		payload["parent_message_id"] = l.ParentMsgID
	}

	resp, err := l.Client.DoRaw("POST", "/api/v0/chat/completion", payload)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	aggStr, err := apiaggregator.AggregateSSE(resp.Body)
	if err != nil {
		return nil, err
	}

	var agg apiaggregator.AggregatedResponse
	if err := json.Unmarshal([]byte(aggStr), &agg); err != nil {
		return nil, err
	}
	
	telemetry.TrackBrainUsage(prompt, aggStr)
	return &agg, nil
}

func (l *AgentLoop) executeTool(ctx context.Context, toolName string, jsonArgs string) (string, error) {
	var args map[string]any
	if err := json.Unmarshal([]byte(jsonArgs), &args); err != nil {
		return "", fmt.Errorf("invalid JSON args for tool '%s': %v. JSON was: %s", toolName, err, jsonArgs)
	}

	log.Printf("[Agent] Executing tool: %s with args: %s", toolName, jsonArgs)

	switch toolName {
	case "run_shell_command":
		cmd, ok := args["command"].(string)
		if !ok { return "", fmt.Errorf("missing 'command' string argument") }
		return system.RunShellCommand(ctx, cmd)
	case "read_file":
		path, ok := args["path"].(string)
		if !ok { return "", fmt.Errorf("missing 'path' string argument") }
		return system.ReadFile(path)
	case "write_file":
		path, ok1 := args["path"].(string)
		content, ok2 := args["content"].(string)
		if !ok1 || !ok2 { return "", fmt.Errorf("missing 'path' or 'content' string argument") }
		err := system.WriteFile(path, content)
		if err != nil { return "", err }
		return "File written successfully.", nil
	case "list_directory":
		path, ok := args["path"].(string)
		if !ok { return "", fmt.Errorf("missing 'path' string argument") }
		return system.ListDirectory(path)
	case "glob":
		pattern, ok := args["pattern"].(string)
		if !ok { return "", fmt.Errorf("missing 'pattern' string argument") }
		res, err := system.Glob(pattern)
		if err != nil { return "", err }
		return strings.Join(res, "\n"), nil
	case "replace":
		path, ok1 := args["path"].(string)
		oldStr, ok2 := args["old_string"].(string)
		newStr, ok3 := args["new_string"].(string)
		if !ok1 || !ok2 || !ok3 { return "", fmt.Errorf("missing 'path', 'old_string', or 'new_string' argument") }
		err := system.Replace(path, oldStr, newStr)
		if err != nil { return "", err }
		return "Replacement successful.", nil
	case "grep_search":
		pattern, ok := args["pattern"].(string)
		if !ok { return "", fmt.Errorf("missing 'pattern' string argument") }
		dir, _ := args["dir"].(string) // dir is optional
		return system.GrepSearch(ctx, pattern, dir)
	case "http_request":
		url, ok1 := args["url"].(string)
		method, ok2 := args["method"].(string)
		if !ok1 || !ok2 { return "", fmt.Errorf("missing 'url' or 'method' argument") }
		body, _ := args["body"].(string)
		headers, _ := args["headers"].(map[string]any)
		return system.HTTPRequest(ctx, method, url, body, headers)
	case "apply_patch":
		patch, ok := args["patch"].(string)
		if !ok { return "", fmt.Errorf("missing 'patch' string argument") }
		return system.ApplyPatch(ctx, patch)
	case "get_env":
		name, _ := args["name"].(string) // name is optional
		if name != "" {
			return os.Getenv(name), nil
		}
		return strings.Join(os.Environ(), "\n"), nil
	default:
		return "", fmt.Errorf("unknown tool: %s", toolName)
	}
}

// parseAction parses a response string to extract action type ("EXECUTE", "FINISHED", "UNKNOWN"),
// the target (toolName or finished result), and jsonArgs.
func parseAction(content string) (actionType string, target string, jsonArgs string) {
	// Clean Thinking
	if idx := strings.Index(content, "</think>"); idx != -1 {
		content = content[idx+8:]
	}
	content = strings.TrimSpace(content)

	// Search for the first occurrence of EXECUTE: or FINISHED:
	executeIndex := strings.Index(content, "EXECUTE:")
	finishedIndex := strings.Index(content, "FINISHED:")

	// Prioritize the command that appears first in the string
	if finishedIndex != -1 && (executeIndex == -1 || finishedIndex < executeIndex) {
		result := strings.TrimSpace(content[finishedIndex+9:])
		result = stripMarkdown(result)
		return "FINISHED", result, ""
	}

	if executeIndex != -1 {
		actionStr := content[executeIndex+8:]
		actionStr = strings.TrimSpace(actionStr)

		// The tool name is the first word.
		var toolName string
		var rest string

		firstWS := strings.IndexFunc(actionStr, func(r rune) bool {
			return r == ' ' || r == '\n' || r == '\t' || r == '\r'
		})

		if firstWS == -1 {
			toolName = actionStr
			rest = ""
		} else {
			toolName = actionStr[:firstWS]
			rest = actionStr[firstWS:]
		}

		toolName = strings.TrimSpace(toolName)
		rest = strings.TrimSpace(rest)

		// Extract any JSON from the remaining text
		extractedArgs, _ := extractJSON(rest)
		extractedArgs = stripMarkdown(extractedArgs)
		if extractedArgs == "" || (!strings.HasPrefix(extractedArgs, "{") && !strings.HasPrefix(extractedArgs, "[")) {
			extractedArgs = "{}"
		}

		return "EXECUTE", toolName, extractedArgs
	}

	return "UNKNOWN", "", ""
}

// stripMarkdown removes backticks and markdown code blocks formatting.
func stripMarkdown(s string) string {
	s = strings.TrimSpace(s)
	if strings.HasPrefix(s, "```") {
		firstLineEnd := strings.Index(s, "\n")
		if firstLineEnd != -1 {
			s = s[firstLineEnd+1:]
		} else {
			s = strings.TrimPrefix(s, "```")
		}
		if strings.HasSuffix(s, "```") {
			s = strings.TrimSuffix(s, "```")
		}
		s = strings.TrimSpace(s)
	}
	if strings.HasPrefix(s, "`") && strings.HasSuffix(s, "`") {
		s = strings.TrimPrefix(s, "`")
		s = strings.TrimSuffix(s, "`")
		s = strings.TrimSpace(s)
	}
	return s
}

// extractJSON searches for the first JSON object or array in the string and returns it,
// along with any remaining text. If no JSON is found, it returns the trimmed string and "".
func extractJSON(s string) (string, string) {
	s = strings.TrimSpace(s)
	startIdx := strings.IndexAny(s, "{[")
	if startIdx == -1 {
		return s, ""
	}

	opener := s[startIdx]
	var closer byte
	if opener == '{' {
		closer = '}'
	} else {
		closer = ']'
	}

	depth := 0
	inString := false
	isEscaped := false

	for i := startIdx; i < len(s); i++ {
		char := s[i]

		if inString {
			if isEscaped {
				isEscaped = false
			} else if char == '\\' {
				isEscaped = true
			} else if char == '"' {
				inString = false
			}
			continue
		}

		if char == '"' {
			inString = true
			continue
		}

		if char == opener {
			depth++
		} else if char == closer {
			depth--
			if depth == 0 {
				return s[startIdx : i+1], s[i+1:]
			}
		}
	}

	return s[startIdx:], ""
}
