package base_image_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"

	"sue.com/application-profiler/configuration"
	base_image "sue.com/application-profiler/steprunner/steps/baseImage"
)

var (
	dummyLangConf configuration.LanguageConfig = configuration.LanguageConfig{
		Language:          "lipsum",
		VersionFlag:       "--version",
		VersionRegex:      `\d+\.\d+`,
		BaseImageProvider: "open-lorem-ipsum",
		ArtifactType:      "lps",
	}
	expectedCommand = fmt.Sprintf("%s %s", dummyLangConf.Language, dummyLangConf.VersionFlag)
)

func checkErr(assert *assert.Assertions, err error) {
	if err != nil {
		assert.Fail(err.Error())
	}
}

func TestBuildCommand(t *testing.T) {
	assert := assert.New(t)

	actualCommand, err := base_image.BuildCommand(dummyLangConf)
	checkErr(assert, err)

	assert.Equal(expectedCommand, actualCommand)
}
