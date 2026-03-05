package executor

import (
	"bytes"
	"os/exec"
)

type ScanExecutor struct{}

func NewScanExecutor() *ScanExecutor { return &ScanExecutor{} }

