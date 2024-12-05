package base_image_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/mock"

	"sue.com/application-profiler/configuration"
	base_image "sue.com/application-profiler/steprunner/steps/baseImage"
)

var (
	dummyLangConf configuration.LanguageConfig = configuration.LanguageConfig{
		Language:          "lipsum",
		VersionFlag:       "--version",
		VersionRegex:      "\\d+\\.\\d+",
		BaseImageProvider: "open-lorem-ipsum",
		ArtifactType:      "lps",
	}
	expectedCommand = fmt.Sprintf("%s %s", dummyLangConf.Language, dummyLangConf.VersionFlag)
)

type MockSudoClient struct {
	mock.Mock
}

func (m *MockSudoClient) RunCommand(command string) (string, error) {
	args := m.Called(command)
	return args.Get(0).(string), args.Error(1)
}

type MockConfiguration struct {
	mock.Mock
}

func (m *MockConfiguration) GetLanguageConfig(language string) (configuration.LanguageConfig, error) {
	args := m.Called(language)
	return args.Get(0).(configuration.LanguageConfig), args.Error(1)
}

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

// func TestExecuteGetBaseImageCommand(t *testing.T) {
// 	assert := assert.New(t)

// 	dummyArgs := map[string]interface{}{
// 		"language": "lipsum",
// 	}

// 	// Setup Mock Configurations
// 	mockConfiguration := &MockConfiguration{}
// 	mockConfiguration.On("GetLanguageConfig", dummyArgs["language"]).Return(dummyLangConf, nil)
// 	origConfiguration := base_image.CGetLanguageConfig
// 	base_image.CGetLanguageConfig = mockConfiguration.GetLanguageConfig

// 	// Setup Mock SudoClient
// 	mockSudoClient := &MockSudoClient{}
// 	mockSudoClient.On("RunCommand", expectedCommand).Return("Open Lipsum AJK 12.01", nil)

// 	// Execute command
// 	base_image.ExecuteGetBaseImageCommand(dummyArgs, mockSudoClient)

// 	base_image.CGetLanguageConfig = origConfiguration
// }
