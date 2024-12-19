package utils

import (
	"fmt"
	"os"
)

func FileExists(path string) bool {
	if _, err := os.Stat(path); os.IsNotExist(err) {
		return false
	}

	return true
}

func WriteToFile(filePath string, content string) error {
	fh, err := os.OpenFile(filePath, os.O_APPEND|os.O_WRONLY|os.O_CREATE, 0600)
	if err != nil {
		return err
	}
	defer fh.Close()

	bytesWritten, err := fh.WriteString(content + "\n")
	if err != nil {
		return err
	}

	if bytesWritten != len(content) {
		return fmt.Errorf("could not write all bytes to file")
	}

	return nil
}

func DeleteFile(filePath string) error {
	err := os.Remove(filePath)
	if err != nil {
		return err
	}

	return nil
}
