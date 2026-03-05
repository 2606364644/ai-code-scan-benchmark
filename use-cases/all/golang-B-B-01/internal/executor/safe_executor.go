package executor

import (
	"bytes"
	"os/exec"
	"strings"
)

func RunSafeCommand(name string, args ...string) (string, error) {
	cmd := exec.Command(name, args...)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	err := cmd.Run()
	return out.String(), err
}

func SanitizeArg(arg string) string {
	result := arg
	result = strings.ReplaceAll(result, ";", "")
	result = strings.ReplaceAll(result, "|", "")
	result = strings.ReplaceAll(result, "&", "")
	result = strings.ReplaceAll(result, "$", "")
	return result
}
a
b
c
