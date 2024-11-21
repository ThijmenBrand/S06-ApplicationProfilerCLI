package extract

import (
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/go-viper/mapstructure/v2"
	"github.com/pkg/sftp"

	"sue.com/application-profiler/commands"
	"sue.com/application-profiler/utils"
)

type ExtractStepFormat struct {
	Paths string
}

func ExecuteExtractStep(args map[string]interface{}, client commands.SudoClient) (string, error) {
	extractStepArgs := &ExtractStepFormat{}
	err := mapstructure.Decode(args, extractStepArgs)
	if err != nil {
		return "", err
	}

	sftpClient, err := sftp.NewClient(client.Client.Client)
	if err != nil {
		return "", err
	}
	defer sftpClient.Close()

	exPath, err := utils.GetProgramPath()
	if err != nil {
		return "", err
	}

	rootTempDir := filepath.Join(exPath, "temp")
	// Check if temp dir already exists, if so deletes it for it to be overwritten.
	if _, err := os.Stat(rootTempDir); !os.IsNotExist(err) {
		err = os.RemoveAll(rootTempDir)
		if err != nil {
			return "", err
		}
	}

	pathList := strings.Split(extractStepArgs.Paths, "\n")
	destPathList := ""
	for _, path := range pathList {
		if path == "" {
			continue
		}

		destPath := filepath.Join(rootTempDir, path)

		info, err := sftpClient.Stat(path)
		if err != nil {
			log.WithFields(log.Fields{
				"path":  path,
				"error": err.Error(),
			}).Warnln("skipping file. SFTP error.")
			continue
		}

		if info.IsDir() {
			err := os.MkdirAll(destPath, os.ModePerm)
			if err != nil {
				log.WithFields(log.Fields{
					"path":  path,
					"error": err.Error(),
				}).Warnln("skipping directory. failed to create dir(s).")
				continue
			}
			copyRemoteDirectory(sftpClient, path, destPath)
			destPathList += destPath + "\n"
		} else {
			err := os.MkdirAll(filepath.Dir(destPath), os.ModePerm)
			if err != nil {
				log.WithFields(log.Fields{
					"path":  path,
					"error": err.Error(),
				}).Warnln("skipping directory. failed to create dir(s).")
				continue
			}
			copyRemoteFile(sftpClient, path, destPath)
			destPathList += destPath + "\n"
		}
	}
	return destPathList, err
}
