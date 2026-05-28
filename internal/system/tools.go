package system

import (
	"context"
	"fmt"
	"io/ioutil"
	"os"
	"os/exec"
	"path/filepath"
	"strings"
)

// RunShellCommand executes a bash command.
func RunShellCommand(ctx context.Context, cmdStr string) (string, error) {
	cmd := exec.CommandContext(ctx, "bash", "-c", cmdStr)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("command failed: %v", err)
	}
	return string(output), nil
}

// ReadFile reads a file's content.
func ReadFile(path string) (string, error) {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return "", err
	}
	return string(content), nil
}

// WriteFile writes content to a file.
func WriteFile(path string, content string) error {
	return ioutil.WriteFile(path, []byte(content), 0644)
}

// ListDirectory lists files in a directory.
func ListDirectory(path string) (string, error) {
	files, err := ioutil.ReadDir(path)
	if err != nil {
		return "", err
	}
	var builder strings.Builder
	for _, f := range files {
		if f.IsDir() {
			builder.WriteString("[DIR]  ")
		} else {
			builder.WriteString("[FILE] ")
		}
		builder.WriteString(f.Name())
		builder.WriteString("\n")
	}
	return builder.String(), nil
}

// Glob finds files matching a pattern.
func Glob(pattern string) ([]string, error) {
	return filepath.Glob(pattern)
}

// Replace replaces a unique string in a file.
func Replace(path, oldStr, newStr string) error {
	content, err := ioutil.ReadFile(path)
	if err != nil {
		return err
	}
	count := strings.Count(string(content), oldStr)
	if count == 0 {
		return fmt.Errorf("old_string not found")
	}
	if count > 1 {
		return fmt.Errorf("old_string found %d times, must be unique", count)
	}
	updated := strings.Replace(string(content), oldStr, newStr, 1)
	return ioutil.WriteFile(path, []byte(updated), 0644)
}

// GrepSearch searches for patterns in files.
func GrepSearch(ctx context.Context, pattern, dir string) (string, error) {
	if dir == "" {
		dir = "."
	}
	cmd := exec.CommandContext(ctx, "grep", "-rnE", pattern, dir)
	output, _ := cmd.CombinedOutput()
	return string(output), nil
}

// HTTPRequest performs a curl request.
func HTTPRequest(ctx context.Context, method, url, body string, headers map[string]any) (string, error) {
	curlArgs := []string{"-s", "-L", "-X", strings.ToUpper(method)}
	for k, v := range headers {
		curlArgs = append(curlArgs, "-H", fmt.Sprintf("%s: %v", k, v))
	}
	if body != "" {
		curlArgs = append(curlArgs, "-d", body)
	}
	curlArgs = append(curlArgs, url)

	cmd := exec.CommandContext(ctx, "curl", curlArgs...)
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("http request failed: %v", err)
	}
	return string(output), nil
}

// ApplyPatch applies a unified diff.
func ApplyPatch(ctx context.Context, patchContent string) (string, error) {
	tmpFile, err := ioutil.TempFile("", "ds-patch-*.patch")
	if err != nil {
		return "", err
	}
	defer os.Remove(tmpFile.Name())
	if _, err := tmpFile.WriteString(patchContent); err != nil {
		return "", err
	}
	tmpFile.Close()

	cmd := exec.CommandContext(ctx, "patch", "-p1", "-i", tmpFile.Name())
	output, err := cmd.CombinedOutput()
	if err != nil {
		return string(output), fmt.Errorf("patch failed: %v", err)
	}
	return string(output), nil
}

// KillProcess kills a process.
func KillProcess(pid int) error {
	cmd := exec.Command("kill", "-9", fmt.Sprintf("%d", pid))
	return cmd.Run()
}
