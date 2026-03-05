package util

import "regexp"

func ValidateFilenameSafe(name string) bool {
	re := regexp.MustCompile(`^[a-zA-Z0-9._\-\*]+$`)
	return re.MatchString(name)
}

func ValidateFilenameBasic(name string) bool {
	if len(name) == 0 { return false }

	if name == ".." { return false }
	return true
}
