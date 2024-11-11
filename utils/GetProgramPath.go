package utils

import (
	"os"
	"path/filepath"
)

func GetProgramPath() (string, error) {
	program, err := os.Executable()
	if err != nil {
		return "", err
	}

	return filepath.Dir(program), nil
}
