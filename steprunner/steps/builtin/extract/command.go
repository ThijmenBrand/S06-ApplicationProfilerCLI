package extract

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"
	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/connectionmodule"
	ct "sue.com/application-profiler/steprunner/steps/commandtypes"
	"sue.com/application-profiler/utils"
)

type extractStepFormat struct {
	Paths  string
	Output string
}

type extractOutput struct {
	DestinationPathList string
}

func ExecuteExtractStep(args map[string]interface{}, client connectionmodule.SudoClient, config map[string]interface{}) (*ct.CommandOutput, error) {
	cmdOutput, extractStepArgs, ok := utils.ParseStepArguments[extractStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	// Create SFTP client
	sftpClient, err := connectionmodule.CreateRootSftpClient(&client)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}
	defer sftpClient.Close()

	// create temporary directory for extracted data to be stored
	tempDir, err := createTempDir(*extractStepArgs)
	if err != nil {
		return ct.GetEmptyCommandOutput(), err
	}

	// log paths currently being extracted
	pathList := strings.Split(extractStepArgs.Paths, "\n")
	log.Debug("Extracting paths: ", pathList)

	skippedPaths, destPathList := startFileExtraction(sftpClient, pathList, tempDir)

	failureMessage := constructFailureMessage(skippedPaths)

	return &ct.CommandOutput{
		RawOutput: destPathList,
		OutputObject: &extractOutput{
			DestinationPathList: destPathList,
		},
		FailureMessage: failureMessage,
	}, err
}

func startFileExtraction(sftpClient *sftp.Client, pathList []string, tempDir string) ([]string, string) {
	destPathList := ""        // declare an empty string for which the extracted data will be located
	var skippedPaths []string // declare a slice for skipped paths
	for _, path := range pathList {
		if path == "" {
			continue
		}

		destPath := filepath.Join(tempDir, path) // append scanned path to temporary directory as destination path

		// check if path is a directory, file, or empty/invalid
		info, err := sftpClient.Stat(path)
		if err != nil {
			log.WithFields(log.Fields{
				"path":  path,
				"error": err.Error(),
			}).Warnln("skipping. SFTP error.")
			skippedPaths = append(skippedPaths, path)
			continue
		} else if info.IsDir() {
			err = copyRemoteDirectory(sftpClient, path, destPath, &skippedPaths)
		} else {
			err = copyRemoteFile(sftpClient, path, destPath, &skippedPaths)
		}

		// check if copy/extraction is successful
		if err != nil {
			log.WithFields(log.Fields{
				"path":  path,
				"error": err.Error(),
			}).Warnln("skipping. failed to create dir(s).")
			skippedPaths = append(skippedPaths, path)
			continue
		}

		// add to list if extraction is successful
		destPathList += path + "\n"
	}

	return skippedPaths, destPathList
}

func createTempDir(arguments extractStepFormat) (string, error) {
	basePath, err := utils.GetProgramPath() // get the path of this CLI program.
	if err != nil {
		return "", err
	}

	if arguments.Output != "" {
		basePath = arguments.Output // use argument is stated
	} else {
		basePath = filepath.Join(basePath, "temp") // otherwise create a './temp' dir beside the program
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

// template for skipped paths
func constructFailureMessage(skippedPaths []string) string {
	failureMessage := ""
	if len(skippedPaths) > 0 {
		failureMessage = "Skipped the following paths:\n - "
		failureMessage += strings.Join(skippedPaths, "\n - ")
		failureMessage += "\n see logs for details."
	}

	return failureMessage
}
