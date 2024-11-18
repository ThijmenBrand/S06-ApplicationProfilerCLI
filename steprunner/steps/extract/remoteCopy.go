package extract

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/utils"

	"github.com/pkg/sftp"
)

func copyRemoteDirectory(sftpClient *sftp.Client, srcPath string, destPath string) error {
	files, err := sftpClient.ReadDir(srcPath)
	if err != nil {
		return err
	}

	for _, file := range files {
		remotePath := filepath.Join(srcPath, file.Name())
		remotePath = strings.ReplaceAll(remotePath, "\\", "/")
		localPath := filepath.Join(destPath, file.Name())

		if file.IsDir() {
			err := os.MkdirAll(localPath, os.ModePerm)
			if err != nil {
				return fmt.Errorf("Failed to create '%s' directory: %v", localPath, err)
			}
			err = copyRemoteDirectory(sftpClient, remotePath, localPath)
			if err != nil {
				log.Warnf("Skipping '%s' due to error: %v\n", localPath, err)
				continue
			}
		} else {
			err := copyRemoteFile(sftpClient, remotePath, localPath)
			if err != nil {
				log.Warnf("Skipping '%s' due to error: %v\n", localPath, err)
				continue
			}
		}
	}
	return nil
}

func copyRemoteFile(sftpClient *sftp.Client, srcPath string, destPath string) error {
	remoteFile, err := sftpClient.Open(srcPath)
	if err != nil {
		return fmt.Errorf("Failed to open remote file %s: %v", srcPath, err)
	}
	defer remoteFile.Close()

	err = utils.CopyFile(remoteFile, destPath)
	if err != nil {
		return fmt.Errorf("Failed to copy remote file %s: %v", srcPath, err)
	}

	return nil
}
