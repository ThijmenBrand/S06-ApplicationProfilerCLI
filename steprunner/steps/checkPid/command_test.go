package checkPid_test

import (
	"fmt"
	"strings"
	"testing"

	"github.com/stretchr/testify/assert"
	"sue.com/application-profiler/steprunner/steps/checkPid"
)

var (
	dummyStartCommand = "lipsum -p --JaX 1024 --verbose -j foobar"
	expectedCommand   = fmt.Sprintf("pgrep -af %s | grep -v grep | head -n 1", strings.ReplaceAll(dummyStartCommand, " ", ".*"))
)

// func checkErr(assert *assert.Assertions, err error) {
// 	if err != nil {
// 		assert.Fail(err.Error())
// 	}
// }

func TestBuildCatCommand(t *testing.T) {
	assert := assert.New(t)
	actualCommand := checkPid.BuildCatCommand(dummyStartCommand) //TODO: Rename BuildCatCommand to BuildCheckPidCommand
	assert.Equal(expectedCommand, actualCommand)
}
