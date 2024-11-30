package extract

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"

	log "github.com/sirupsen/logrus"

	"github.com/go-viper/mapstructure/v2"
	"github.com/pkg/sftp"

	"sue.com/application-profiler/commands"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type ExtractStepFormat struct {
	Paths  string
	Output string
}

func ExecuteExtractStep(args map[string]interface{}, client commands.SudoClient) (*ct.CommandOutput, error) {
	extractStepArgs := &ExtractStepFormat{}
	err := mapstructure.Decode(args, extractStepArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	grantPasswordlessSudo(client, client.Client.User())

	sftpClient, err := sftp.NewClient(client.Client.Client)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}
	defer sftpClient.Close()

	tempDir, err := createTempDir(*extractStepArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	pathList := strings.Split(extractStepArgs.Paths, "\n")
	log.Debug("Extracting paths: ", pathList)
	destPathList := ""
	var skippedPaths []string
	for _, path := range pathList {
		if path == "" {
			continue
		}

		destPath := filepath.Join(tempDir, path)

		info, err := sftpClient.Stat(path)
		if err != nil {
			log.WithFields(log.Fields{
				"path":  path,
				"error": err.Error(),
			}).Warnln("skipping. SFTP error.")
			skippedPaths = append(skippedPaths, path)
			continue
		}

		if info.IsDir() {
			err = copyRemoteDirectory(sftpClient, path, destPath)
		} else {
			err = copyRemoteFile(sftpClient, path, destPath)
		}

		if err != nil {
			log.WithFields(log.Fields{
				"path":  path,
				"error": err.Error(),
			}).Warnln("skipping. failed to create dir(s).")
			skippedPaths = append(skippedPaths, path)
			continue
		}

		destPathList += path + "\n"
	}

	failureMessage := ""
	if len(skippedPaths) > 0 {
		failureMessage = "Skipped the following paths:\n - "
		failureMessage += strings.Join(skippedPaths, "\n - ")
		failureMessage += "\n see logs for details."
	}

	removePasswordlessSudo(client, client.Client.User())

	return &ct.CommandOutput{RawOutput: destPathList, FailureMessage: failureMessage}, err
}

func createTempDir(arguments ExtractStepFormat) (string, error) {
	basePath, err := utils.GetProgramPath()
	if err != nil {
		return "", err
	}

	if arguments.Output != "" {
		basePath = arguments.Output
	} else {
		basePath = filepath.Join(basePath, "temp")
	}

	log.Debugf("Creating temp dir: %s", basePath)
	err = os.MkdirAll(basePath, os.ModePerm)
	if err != nil {
		return "", err
	}

	err = removeTempDirIfExists(basePath)
	if err != nil {
		return "", err
	}

	return basePath, nil
}

func removeTempDirIfExists(tempDir string) error {
	// Check if temp dir already exists, if so deletes it for it to be overwritten.
	if _, err := os.Stat(tempDir); !os.IsNotExist(err) {
		err = os.RemoveAll(tempDir)
		if err != nil {
			return err
		}
	}

	return nil
}

func grantPasswordlessSudo(client commands.SudoClient, username string) error {
	command := fmt.Sprintf("echo '%s ALL=(ALL) NOPASSWD:ALL' | sudo tee /etc/sudoers.d/%s", username, username)
	_, err := client.RunCommand(command)
	return err
}

func removePasswordlessSudo(client commands.SudoClient, username string) error {
	command := fmt.Sprintf("sudo rm /etc/sudoers.d/%s", username)
	_, err := client.RunCommand(command)
	return err
}
