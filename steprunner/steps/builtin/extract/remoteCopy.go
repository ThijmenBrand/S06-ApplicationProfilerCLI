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

func copyRemoteDirectory(sftpClient *sftp.Client, srcPath string, destPath string, skippedPaths *[]string) error {
	// check and read the directory for contents
	contents, err := sftpClient.ReadDir(srcPath)
	if err != nil {
		return err
	}

	for _, content := range contents {
		remotePath := filepath.Join(srcPath, content.Name())
		remotePath = strings.ReplaceAll(remotePath, "\\", "/") // replace windows filesystem path with linux filesystem
		localPath := filepath.Join(destPath, content.Name())

		if content.IsDir() { // if content is a directory, do a recursion
			//create path/directory in the temp directory
			err := os.MkdirAll(localPath, os.ModePerm)
			if err != nil {
				return fmt.Errorf("failed to create '%s' directory: %v", localPath, err)
			}
			err = copyRemoteDirectory(sftpClient, remotePath, localPath, skippedPaths)
			if err != nil {
				log.WithFields(log.Fields{
					"path":  localPath,
					"error": err.Error(),
				}).Warnln("skipping directory due to error.")
				*skippedPaths = append(*skippedPaths, localPath)
				continue
			}
		} else { // if content is a file, copy file instead
			err := copyRemoteFile(sftpClient, remotePath, localPath, skippedPaths)
			if err != nil {
				log.WithFields(log.Fields{
					"path":  localPath,
					"error": err.Error(),
				}).Warnf("skipping file due to error.")
				continue
			}
		}
	}
	return nil
}

func copyRemoteFile(sftpClient *sftp.Client, srcPath string, destPath string, skippedPaths *[]string) error {
	remoteFile, err := sftpClient.Open(srcPath)
	if err != nil {
		*skippedPaths = append(*skippedPaths, destPath)
		return fmt.Errorf("failed to open remote file %s: %v", srcPath, err)
	}
	defer remoteFile.Close()

	//remove last element from destPath, because it is the file name
	destBasePath := destPath[:len(destPath)-len(filepath.Base(destPath))]
	err = os.MkdirAll(destBasePath, os.ModePerm)
	if err != nil {
		return err
	}

	err = utils.CopyFile(remoteFile, destPath)
	if err != nil {
		*skippedPaths = append(*skippedPaths, destPath)
		return fmt.Errorf("failed to copy remote file %s: %v", srcPath, err)
	}

	return nil
}
