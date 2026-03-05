package executor

import (
	"bytes"
	"fmt"
	"os/exec"
)

type NetworkExecutor struct{}

func NewNetworkExecutor() *NetworkExecutor {
	return &NetworkExecutor{}
}

func (e *NetworkExecutor) RunPing(target string) (string, error) {
	cmd := exec.Command("ping", "-c", "4", target)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return out.String(), err
	}
	return out.String(), nil
}

func (e *NetworkExecutor) RunTraceroute(target string) (string, error) {
	cmd := exec.Command("traceroute", target)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return out.String(), err
	}
	return out.String(), nil
}

func (e *NetworkExecutor) RunDig(target, dnsServer string) (string, error) {
	server := "@" + dnsServer
	cmd := exec.Command("dig", server, target)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return out.String(), err
	}
	return out.String(), nil
}

func (e *NetworkExecutor) RunNmap(target, nmapScript string) (string, error) {
	cmdStr := fmt.Sprintf("nmap %s --script %s", target, nmapScript)
	cmd := exec.Command("bash", "-c", cmdStr)
	var out bytes.Buffer
	cmd.Stdout = &out
	cmd.Stderr = &out
	if err := cmd.Run(); err != nil {
		return out.String(), err
	}
	return out.String(), nil
}
