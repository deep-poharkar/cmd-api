package utils

import (
	"context"
	"fmt"
	"os/exec"
	"runtime"
	"strings"
	"time"
)

// config for command execution
type ExecutorConfig struct {
	Timeout time.Duration
}

func DefaultExecutorConfig() ExecutorConfig {
	return ExecutorConfig{
		Timeout: 30 * time.Second,
	}
}

// executes a shell command
func ExecuteCommand(command string, config ExecutorConfig) (string, error) {
	if strings.TrimSpace(command) == "" {
		return "", fmt.Errorf("command cannot be empty")
	}

	//  context with timeout
	ctx, cancel := context.WithTimeout(context.Background(), config.Timeout)
	defer cancel()

	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.CommandContext(ctx, "cmd", "/C", command)
	} else {
		cmd = exec.CommandContext(ctx, "sh", "-c", command)
	}

	// exec command and capture output
	output, err := cmd.CombinedOutput()

	// Handle different types of errors
	if err != nil {
		// Check if it's a timeout
		if ctx.Err() == context.DeadlineExceeded {
			return "", fmt.Errorf("command timed out after %v", config.Timeout)
		}

		// Check if it's a command not found error
		if strings.Contains(err.Error(), "executable file not found") ||
			strings.Contains(err.Error(), "command not found") ||
			strings.Contains(strings.ToLower(err.Error()), "not recognized") {
			return "", fmt.Errorf("command not found: %s", command)
		}

		if len(output) > 0 {
			return string(output), fmt.Errorf("command failed: %v", err)
		}
		return "", fmt.Errorf("command failed: %v", err)
	}

	return string(output), nil
}
