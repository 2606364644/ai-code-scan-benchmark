package util

import (
	"bytes"
	"os/exec"
	"runtime"
	"time"
)

type CommandExecutor struct {
	defaultTimeout time.Duration
}

func NewCommandExecutor() *CommandExecutor {
	return &CommandExecutor{
		defaultTimeout: 30 * time.Second,
	}
}

func (e *CommandExecutor) ExecuteWithTimeout(command string, timeout time.Duration) (string, error) {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {

		cmd = exec.Command("cmd", "/C", command)
	} else {

		cmd = exec.Command("sh", "-c", command)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	if err := cmd.Start(); err != nil {
		return "", err
	}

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
