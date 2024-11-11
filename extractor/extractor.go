package extractor

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"
	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/utils"
)

func ExtractFromRemotePath(paths string, client commands.SudoClient) error {
	sftpClient, err := sftp.NewClient(client.Client.Client)
	if err != nil {
		return err
	}
	defer sftpClient.Close()

	exPath, err := utils.GetProgramPath()
	if err != nil {
		return err
	}

	rootTempDir := filepath.Join(exPath, "temp")
	// Check if temp dir already exists, if so deletes it for it to be overwritten.
	if _, err := os.Stat(rootTempDir); !os.IsNotExist(err) {
		err = os.RemoveAll(rootTempDir)
		if err != nil {
			return err
		}
	}

	pathList := strings.Split(paths, "\n")
	for _, path := range pathList {
		if path == "" {
			continue
		}

		destPath := filepath.Join(rootTempDir, path)

		info, err := sftpClient.Stat(path)
		if err != nil {
			fmt.Println(err.Error())
			continue
		}

		if info.IsDir() {
			err := os.MkdirAll(destPath, os.ModePerm)
			if err != nil {
				fmt.Println(err.Error())
				continue
			}
			copyRemoteDirectory(sftpClient, path, destPath)
		} else {
			err := os.MkdirAll(filepath.Dir(destPath), os.ModePerm)
			if err != nil {
				fmt.Println(err.Error())
				continue
			}
			copyRemoteFile(sftpClient, path, destPath)
		}
	}
	return nil
}
