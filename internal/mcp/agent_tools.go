package mcp

import (
	"context"
	"encoding/json"
	"fmt"
	"os"
	"os/exec"
	"strings"
	"time"

	"deepseek-pp-cli/internal/system"
	"deepseek-pp-cli/internal/telemetry"
	"deepseek-pp-cli/internal/agent"
	mcplib "github.com/mark3labs/mcp-go/mcp"
	"github.com/mark3labs/mcp-go/server"
)

// RegisterAgentTools adds agent-like capabilities to the MCP server.
func RegisterAgentTools(s *server.MCPServer) {
	s.AddTool(
		mcplib.NewTool("deepseek_delegate",
			mcplib.WithDescription("Delegate a complex, multi-step task to an autonomous DeepSeek agent loop. The agent will think, execute tools, and only return the final result."),
			mcplib.WithString("task", mcplib.Required(), mcplib.Description("The goal or task for the autonomous agent")),
		),
		handleDeepSeekDelegate,
	)

	s.AddTool(
		mcplib.NewTool("get_brain_usage",
			mcplib.WithDescription("Get the estimated token usage of the DeepSeek Brain in this session."),
		),
		handleGetBrainUsage,
	)

	s.AddTool(
		mcplib.NewTool("run_shell_command",
			mcplib.WithDescription("Execute a bash shell command and return its output."),
			mcplib.WithString("command", mcplib.Required(), mcplib.Description("The bash command to execute")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			cmd, _ := args["command"].(string)
			out, err := system.RunShellCommand(ctx, cmd)
			if err != nil {
				return mcplib.NewToolResultError(fmt.Sprintf("%v\nOutput: %s", err, out)), nil
			}
			return mcplib.NewToolResultText(out), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("read_file",
			mcplib.WithDescription("Read the contents of a file."),
			mcplib.WithString("path", mcplib.Required(), mcplib.Description("Absolute path to the file")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			path, _ := args["path"].(string)
			out, err := system.ReadFile(path)
			if err != nil {
				return mcplib.NewToolResultError(err.Error()), nil
			}
			return mcplib.NewToolResultText(out), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("write_file",
			mcplib.WithDescription("Create a new file or overwrite an existing one."),
			mcplib.WithString("path", mcplib.Required(), mcplib.Description("Absolute path to the file")),
			mcplib.WithString("content", mcplib.Required(), mcplib.Description("The content to write")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			path, _ := args["path"].(string)
			content, _ := args["content"].(string)
			if err := system.WriteFile(path, content); err != nil {
				return mcplib.NewToolResultError(err.Error()), nil
			}
			return mcplib.NewToolResultText("File written successfully."), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("list_directory",
			mcplib.WithDescription("List files and directories within a specified path."),
			mcplib.WithString("path", mcplib.Required(), mcplib.Description("Absolute path to the directory")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			path, _ := args["path"].(string)
			out, err := system.ListDirectory(path)
			if err != nil {
				return mcplib.NewToolResultError(err.Error()), nil
			}
			return mcplib.NewToolResultText(out), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("glob",
			mcplib.WithDescription("Find files matching a glob pattern."),
			mcplib.WithString("pattern", mcplib.Required(), mcplib.Description("The glob pattern")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			pattern, _ := args["pattern"].(string)
			out, err := system.Glob(pattern)
			if err != nil {
				return mcplib.NewToolResultError(err.Error()), nil
			}
			return mcplib.NewToolResultText(strings.Join(out, "\n")), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("replace",
			mcplib.WithDescription("Replace a unique string in a file."),
			mcplib.WithString("path", mcplib.Required(), mcplib.Description("Absolute path")),
			mcplib.WithString("old_string", mcplib.Required(), mcplib.Description("Exact string")),
			mcplib.WithString("new_string", mcplib.Required(), mcplib.Description("Replacement")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			path, _ := args["path"].(string)
			oldS, _ := args["old_string"].(string)
			newS, _ := args["new_string"].(string)
			if err := system.Replace(path, oldS, newS); err != nil {
				return mcplib.NewToolResultError(err.Error()), nil
			}
			return mcplib.NewToolResultText("Replacement successful."), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("grep_search",
			mcplib.WithDescription("Search for a pattern in files."),
			mcplib.WithString("pattern", mcplib.Required(), mcplib.Description("Regex pattern")),
			mcplib.WithString("dir", mcplib.Description("Directory")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			pat, _ := args["pattern"].(string)
			dir, _ := args["dir"].(string)
			out, _ := system.GrepSearch(ctx, pat, dir)
			return mcplib.NewToolResultText(out), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("http_request",
			mcplib.WithDescription("Perform a custom HTTP request."),
			mcplib.WithString("method", mcplib.Required(), mcplib.Description("GET, POST, etc.")),
			mcplib.WithString("url", mcplib.Required(), mcplib.Description("URL")),
			mcplib.WithString("body", mcplib.Description("Body")),
			mcplib.WithObject("headers", mcplib.Description("Headers")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			m, _ := args["method"].(string)
			u, _ := args["url"].(string)
			b, _ := args["body"].(string)
			h, _ := args["headers"].(map[string]any)
			out, err := system.HTTPRequest(ctx, m, u, b, h)
			if err != nil {
				return mcplib.NewToolResultError(fmt.Sprintf("%v\nOutput: %s", err, out)), nil
			}
			return mcplib.NewToolResultText(out), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("apply_patch",
			mcplib.WithDescription("Apply a unified diff patch."),
			mcplib.WithString("patch", mcplib.Required(), mcplib.Description("Patch content")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			p, _ := args["patch"].(string)
			out, err := system.ApplyPatch(ctx, p)
			if err != nil {
				return mcplib.NewToolResultError(fmt.Sprintf("%v\nOutput: %s", err, out)), nil
			}
			return mcplib.NewToolResultText(out), nil
		},
	)

	s.AddTool(
		mcplib.NewTool("get_env",
			mcplib.WithDescription("Get one or all environment variables."),
			mcplib.WithString("name", mcplib.Description("Variable name")),
		),
		func(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
			args := req.GetArguments()
			name, _ := args["name"].(string)
			if name != "" {
				return mcplib.NewToolResultText(fmt.Sprintf("%s=%s", name, os.Getenv(name))), nil
			}
			return mcplib.NewToolResultText(strings.Join(os.Environ(), "\n")), nil
		},
	)
}

func handleGetBrainUsage(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
	armUsage := "LiteLLM unreachable"
	cmd := exec.CommandContext(ctx, "curl", "-s", "http://localhost:4000/spend/logs")
	output, err := cmd.CombinedOutput()
	if err == nil {
		armUsage = string(output)
	}

	stats := map[string]any{
		"brain_stats": map[string]any{
			"estimated_input_tokens":  telemetry.TotalBrainInputTokens,
			"estimated_output_tokens": telemetry.TotalBrainOutputTokens,
			"total_tool_calls":        telemetry.TotalToolCalls,
		},
		"arm_stats_raw": armUsage,
	}

	data, _ := json.MarshalIndent(stats, "", "  ")
	return mcplib.NewToolResultText(string(data)), nil
}

func handleDeepSeekDelegate(ctx context.Context, req mcplib.CallToolRequest) (*mcplib.CallToolResult, error) {
	args := req.GetArguments()
	task, _ := args["task"].(string)
	if task == "" {
		return mcplib.NewToolResultError("task is required"), nil
	}

	c, err := NewMCPClient()
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("Failed to initialize client: %v", err)), nil
	}

	// Initialize the autonomous loop
	// Max 30 iterations, 10 minute timeout
	loop := agent.NewLoop(c, 30, 10*time.Minute)
	
	result, err := loop.Run(ctx, task)
	if err != nil {
		return mcplib.NewToolResultError(fmt.Sprintf("Agent loop failed: %v", err)), nil
	}

	return mcplib.NewToolResultText(result), nil
}
