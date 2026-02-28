package util

import (
	"bytes"
	"os/exec"
	"runtime"
	"time"
)

// CommandExecutor provides functionality to execute system commands
type CommandExecutor struct {
	defaultTimeout time.Duration
}

// NewCommandExecutor creates a new instance of CommandExecutor
func NewCommandExecutor() *CommandExecutor {
	return &CommandExecutor{
		defaultTimeout: 30 * time.Second,
	}
}

// ExecuteWithTimeout executes a command with a timeout
// SINK POINT: Direct command execution without validation
func (e *CommandExecutor) ExecuteWithTimeout(command string, timeout time.Duration) (string, error) {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		// SINK POINT: Command injection vulnerability - user input directly passed to shell
		cmd = exec.Command("cmd", "/C", command)
	} else {
		// SINK POINT: Command injection vulnerability - user input directly passed to shell
		cmd = exec.Command("sh", "-c", command)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	// Start the command
	if err := cmd.Start(); err != nil {
		return "", err
	}

	// Wait with timeout
	done := make(chan error)
	go func() {
		done <- cmd.Wait()
	}()

	select {
	case <-time.After(timeout):
		cmd.Process.Kill()
		return "", exec.ErrWaitDelay
	case err := <-done:
		if err != nil {
			return stderr.String(), err
		}
		return stdout.String(), nil
	}
}
