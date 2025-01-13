package extract

import (
	"os"
	"path/filepath"
	"strings"

	"github.com/pkg/sftp"
	log "github.com/sirupsen/logrus"

	"sue.com/application-profiler/connectionmodule"
	step_utils "sue.com/application-profiler/steprunner/steps/utils"
	"sue.com/application-profiler/utils"
)

type extractStepFormat struct {
	Paths  []any
	Output string
}

type extractOutput struct {
	DestinationPathList string
}

func ExecuteExtractStep(args map[string]interface{}, client connectionmodule.SudoClient, config map[string]interface{}) (*step_utils.CommandOutput, error) {
	cmdOutput, extractStepArgs, ok := step_utils.ParseStepArguments[extractStepFormat](args)
	if !ok {
		return cmdOutput, nil
	}

	// Create SFTP client
	sftpClient, err := connectionmodule.CreateRootSftpClient(&client)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}
	defer sftpClient.Close()

	// create temporary directory for extracted data to be stored
	tempDir, err := createTempDir(*extractStepArgs)
	if err != nil {
		return step_utils.GetEmptyCommandOutput(), err
	}

	// log paths currently being extracted
	var pathList []string
	for _, path := range extractStepArgs.Paths {
		//if path is a string, try to split it by newlines, if it is a list, append its items to the pathlist, all other types are not supported and will throw an eror
		switch ptype := path.(type) {
		case string:
			pathList = append(pathList, strings.Split(ptype, "\n")...)
		case []any:
			for _, p := range ptype {
				pathList = append(pathList, p.(string))
			}
		default:
			log.WithFields(log.Fields{
				"path": ptype,
			}).Warnln("skipping. unsupported path type.")
		}
	}

	log.Debug("Extracting paths: ", pathList)

	skippedPaths, destPathList := startFileExtraction(sftpClient, pathList, tempDir)

	failureMessage := constructFailureMessage(skippedPaths)

	return step_utils.CreateCommandOutput(destPathList, &extractOutput{
		DestinationPathList: destPathList,
	}, failureMessage), nil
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
