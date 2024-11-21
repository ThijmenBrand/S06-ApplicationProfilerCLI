package utils

import (
	"os"
	"path/filepath"
	"strings"
)

func GetProgramPath() (string, error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}

	return filepath.Dir(program), nil
}

func WindowsToLinuxFilePath(path string) string {
	return strings.ReplaceAll(path, "\\", "/")
}
