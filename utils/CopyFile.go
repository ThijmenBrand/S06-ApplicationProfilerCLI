package utils

import (
	"io"
	"os"

	"github.com/sirupsen/logrus"
)

func CopyFile(srcFile io.Reader, destPath string) error {
	destFile, err := os.Create(destPath)
	if err != nil {
		return err
	}
	defer destFile.Close()

	logrus.Debugf("Copying file from %s to %s", srcFile, destPath)

	_, err = io.Copy(destFile, srcFile)
	if err != nil {
		return err
	}
	return nil
}
