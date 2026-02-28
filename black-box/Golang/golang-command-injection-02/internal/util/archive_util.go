package util

import (
	"bytes"
	"fmt"
	"os/exec"
	"runtime"
)

// ArchiveUtil provides utility functions for archive operations
type ArchiveUtil struct{}

// NewArchiveUtil creates a new instance of ArchiveUtil
func NewArchiveUtil() *ArchiveUtil {
	return &ArchiveUtil{}
}

// CreateArchive creates a compressed archive using system commands
// SINK POINT: Command execution happens here
func (u *ArchiveUtil) CreateArchive(sourcePath, outputPath, format string, level int) (string, error) {
	var command string

	// Build command based on format and OS
	if runtime.GOOS == "windows" {
		// Use PowerShell or 7z on Windows
		switch format {
		case "zip":
			// SINK POINT: Command execution with user-controlled paths
			command = fmt.Sprintf("powershell Compress-Archive -Path '%s' -DestinationPath '%s'",
				sourcePath, outputPath)
		case "tar", "tar.gz":
			// Assume 7z is installed
			command = fmt.Sprintf("7z a '%s' '%s'", outputPath, sourcePath)
		default:
			return "", fmt.Errorf("unsupported format: %s", format)
		}
	} else {
		// Use tar/zip on Unix
		switch format {
		case "zip":
			// SINK POINT: Command injection vulnerability
			command = fmt.Sprintf("zip -r '%s' '%s'", outputPath, sourcePath)
			if level > 0 {
				command = fmt.Sprintf("zip -%d -r '%s' '%s'", level, outputPath, sourcePath)
			}
		case "tar":
			command = fmt.Sprintf("tar -cf '%s' '%s'", outputPath, sourcePath)
		case "tar.gz":
			command = fmt.Sprintf("tar -czf '%s' '%s'", outputPath, sourcePath)
		default:
			return "", fmt.Errorf("unsupported format: %s", format)
		}
	}

	// SINK POINT: Execute command
	return u.executeCommand(command)
}

// executeCommand executes a shell command and returns the output
// SINK POINT: Final command execution point
func (u *ArchiveUtil) executeCommand(command string) (string, error) {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {
		// SINK POINT: Execute via cmd.exe
		cmd = exec.Command("cmd", "/C", command)
	} else {
		// SINK POINT: Execute via shell
		cmd = exec.Command("sh", "-c", command)
	}

	var stdout, stderr bytes.Buffer
	cmd.Stdout = &stdout
	cmd.Stderr = &stderr

	err := cmd.Run()
	if err != nil {
		return stderr.String(), err
	}

	return stdout.String(), nil
}
