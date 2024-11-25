package extract

import (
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
	Paths string
}

func ExecuteExtractStep(args map[string]interface{}, client commands.SudoClient) (*ct.CommandOutput, error) {
	extractStepArgs := &ExtractStepFormat{}
	err := mapstructure.Decode(args, extractStepArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	sftpClient, err := sftp.NewClient(client.Client.Client)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}
	defer sftpClient.Close()

	exPath, err := utils.GetProgramPath()
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	rootTempDir := filepath.Join(exPath, "temp")
	// Check if temp dir already exists, if so deletes it for it to be overwritten.
	if _, err := os.Stat(rootTempDir); !os.IsNotExist(err) {
		err = os.RemoveAll(rootTempDir)
		if err != nil {
			return ct.GetEmptyCommandOutput(), err
		}
	}

	pathList := strings.Split(extractStepArgs.Paths, "\n")
	destPathList := ""
	var skippedPaths []string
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
			}).Warnln("skipping. SFTP error.")
			skippedPaths = append(skippedPaths, path)
			continue
		}

		if info.IsDir() {
			err = os.MkdirAll(destPath, os.ModePerm)
		} else {
			err = os.MkdirAll(filepath.Dir(destPath), os.ModePerm)
		}

		if err != nil {
			log.WithFields(log.Fields{
				"path":  path,
				"error": err.Error(),
			}).Warnln("skipping. failed to create dir(s).")
			skippedPaths = append(skippedPaths, path)
			continue
		}

		copyRemoteFile(sftpClient, path, destPath)
		destPathList += path + "\n"
	}

	failureMessage := ""
	if len(skippedPaths) > 0 {
		failureMessage = "Skipped the following paths:\n - "
		failureMessage += strings.Join(skippedPaths, "\n - ")
		failureMessage += "\n see logs for details."
	}

	return &ct.CommandOutput{RawOutput: destPathList, FailureMessage: failureMessage}, err
}
