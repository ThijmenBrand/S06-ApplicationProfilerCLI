package cat_test

import (
	"fmt"
	"testing"

	"github.com/stretchr/testify/assert"
	"sue.com/application-profiler/steprunner/steps/cat"
)

var (
	dummyFilepath   = "/test/lorem/ipsum/dolor/sit_amet.txt"
	expectedCommand = fmt.Sprintf("cat %s", dummyFilepath)
)

// func checkErr(assert *assert.Assertions, err error) {
// 	if err != nil {
// 		assert.Fail(err.Error())
// 	}
// }

func TestBuildCatCommand(t *testing.T) {
	assert := assert.New(t)
	actualCommand := cat.BuildCatCommand(dummyFilepath)
	assert.Equal(expectedCommand, actualCommand)
}
