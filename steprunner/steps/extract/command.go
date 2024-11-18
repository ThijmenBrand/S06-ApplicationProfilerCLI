package extract

import (
	"log"
	"os"
	"path/filepath"
	"strings"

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
	// if _, err := os.Stat(rootTempDir); !os.IsNotExist(err) {
	// 	err = os.RemoveAll(rootTempDir)
	// 	if err != nil {
	// 		return "",err
	// 	}
	// }

	pathList := strings.Split(extractStepArgs.Paths, "\n")
	destPathList := ""
	for _, path := range pathList {
		errLogLead := "Skipping '" + path + "'."
		if path == "" {
			continue
		}

		destPath := filepath.Join(rootTempDir, path)

		info, err := sftpClient.Stat(path)
		if err != nil {
			log.Println(errLogLead, " SFTP error: ", err.Error())
			continue
		}

		if info.IsDir() {
			err := os.MkdirAll(destPath, os.ModePerm)
			if err != nil {
				log.Println(errLogLead, " Failed to create dir(s): ", err.Error())
				continue
			}
			copyRemoteDirectory(sftpClient, path, destPath)
			destPathList += destPath + "\n"
		} else {
			err := os.MkdirAll(filepath.Dir(destPath), os.ModePerm)
			if err != nil {
				log.Println(errLogLead, " Failed to create dir(s): ", err.Error())
				continue
			}
			copyRemoteFile(sftpClient, path, destPath)
			destPathList += destPath + "\n"
		}
	}
	return destPathList, err
}
