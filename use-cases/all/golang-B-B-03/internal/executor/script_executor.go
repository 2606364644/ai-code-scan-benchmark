package executor

import (
	"bytes"
	"os/exec"
)

type ScriptExecutor struct{}

func NewScriptExecutor() *ScriptExecutor {
	return &ScriptExecutor{}
}

func (e *ScriptExecutor) RunScript(scriptPath, args string) (string, error) {
	cmdStr := scriptPath + " " + args
	cmd := exec.Command("sh", "-c", cmdStr)
	var out bytes.Buffer
	var errBuf bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &errBuf
	if err := cmd.Run(); err != nil {
		return errBuf.String(), err
	}
	return out.String(), nil
}

func (e *ScriptExecutor) RunSafe(scriptPath string, argList []string) (string, error) {
	args := append([]string{scriptPath}, argList...)
	cmd := exec.Command("sh", args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	if err := cmd.Run(); err != nil {
		return "", err
	}
	return out.String(), nil
}
