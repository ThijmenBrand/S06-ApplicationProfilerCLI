package steprunner

import (
	"github.com/sirupsen/logrus"
	"sue.com/application-profiler/utils"
)

func DetermineStepFile(applicationType string) string {
	fileExtension := ".yml"
	stepFile := "./config/steps/" + applicationType

	if !utils.FileExists(stepFile + fileExtension) {
		fileExtension = ".yaml"
	}

	if !utils.FileExists(stepFile + fileExtension) {
		logrus.Fatalf("No step file found for application type: %s", applicationType)
	}

	return stepFile + fileExtension
}
