package util

import (
	"bytes"
	"fmt"
	"os/exec"
	"runtime"
)

type ArchiveUtil struct{}

func NewArchiveUtil() *ArchiveUtil {
	return &ArchiveUtil{}
}

func (u *ArchiveUtil) CreateArchive(sourcePath, outputPath, format string, level int) (string, error) {
	var command string

	if runtime.GOOS == "windows" {

		switch format {
		case "zip":

			command = fmt.Sprintf("powershell Compress-Archive -Path '%s' -DestinationPath '%s'",
				sourcePath, outputPath)
		case "tar", "tar.gz":

			command = fmt.Sprintf("7z a '%s' '%s'", outputPath, sourcePath)
		default:
			return "", fmt.Errorf("unsupported format: %s", format)
		}
	} else {

		switch format {
		case "zip":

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

	return u.executeCommand(command)
}

func (u *ArchiveUtil) executeCommand(command string) (string, error) {
	var cmd *exec.Cmd

	if runtime.GOOS == "windows" {

		cmd = exec.Command("cmd", "/C", command)
	} else {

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
